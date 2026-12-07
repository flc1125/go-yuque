package yuque

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// RetryPolicy controls retries after connection errors, 429, and retryable server errors.
type RetryPolicy struct {
	MaxRetries int
	MinWait    time.Duration
	MaxWait    time.Duration
}

// ErrUnsafeRedirect indicates that Yuque redirected a request to another origin.
var ErrUnsafeRedirect = errors.New("refusing cross-origin Yuque redirect")

const defaultTimeout = 30 * time.Second

func (config *clientConfig) makeHTTPClient() *http.Client {
	client := http.Client{}
	if config.httpClient != nil {
		client = *config.httpClient
	}
	if client.Timeout == 0 {
		client.Timeout = defaultTimeout
	}
	if config.timeout != nil {
		client.Timeout = *config.timeout
	}

	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	if config.retry.MaxRetries > 0 {
		client.Transport = newReadRetryTransport(transport, config.retry)
	}
	checkRedirect := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !sameOrigin(req.URL, via[0].URL) {
			return ErrUnsafeRedirect
		}
		if !isReadMethod(via[0].Method) {
			return http.ErrUseLastResponse
		}
		if checkRedirect != nil {
			return checkRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &client
}

func sameOrigin(first, second *url.URL) bool {
	return first.Scheme == second.Scheme &&
		strings.EqualFold(first.Hostname(), second.Hostname()) &&
		effectivePort(first) == effectivePort(second)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

type readRetryTransport struct {
	reads  http.RoundTripper
	direct http.RoundTripper
}

func newReadRetryTransport(base http.RoundTripper, policy RetryPolicy) readRetryTransport {
	client := retryablehttp.NewClient()
	client.Logger = nil
	client.ErrorHandler = retryablehttp.PassthroughErrorHandler
	client.RetryMax = policy.MaxRetries
	client.RetryWaitMin = policy.MinWait
	client.RetryWaitMax = policy.MaxWait
	client.HTTPClient = &http.Client{
		Transport: base,
		// The outer client applies the SDK redirect policy to every hop.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return readRetryTransport{reads: &retryablehttp.RoundTripper{Client: client}, direct: base}
}

func (t readRetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if isReadMethod(req.Method) {
		return t.reads.RoundTrip(req)
	}
	return t.direct.RoundTrip(req)
}

func isReadMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}
