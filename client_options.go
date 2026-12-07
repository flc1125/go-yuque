package yuque

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type clientConfig struct {
	baseURL    *url.URL
	userAgent  string
	httpClient *http.Client
	timeout    *time.Duration
	retry      RetryPolicy
}

// ClientOption configures a Yuque client.
type ClientOption func(*clientConfig) error

// WithBaseURL sets the full Yuque API base URL, including /api/v2/ on hosted spaces.
func WithBaseURL(value string) ClientOption {
	return func(config *clientConfig) error {
		endpoint, err := url.Parse(value)
		if err != nil {
			return err
		}
		if (endpoint.Scheme != "https" && endpoint.Scheme != "http") ||
			endpoint.Hostname() == "" || endpoint.User != nil ||
			endpoint.Opaque != "" || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" {
			return errors.New("base URL must be an absolute HTTP or HTTPS URL without credentials, query, or fragment")
		}
		if !strings.HasSuffix(endpoint.Path, "/") {
			endpoint.Path += "/"
			if endpoint.RawPath != "" {
				endpoint.RawPath += "/"
			}
		}
		config.baseURL = endpoint
		return nil
	}
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(userAgent string) ClientOption {
	return func(config *clientConfig) error {
		config.userAgent = userAgent
		return nil
	}
}

// WithHTTPClient supplies HTTP settings and a transport. The SDK copies the client.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(config *clientConfig) error {
		if client == nil {
			return errors.New("HTTP client is required")
		}
		config.httpClient = client
		return nil
	}
}

// WithTimeout sets the time limit for an entire request, including retries.
// Use zero to rely on the request context alone.
func WithTimeout(timeout time.Duration) ClientOption {
	return func(config *clientConfig) error {
		if timeout < 0 {
			return errors.New("HTTP timeout cannot be negative")
		}
		config.timeout = &timeout
		return nil
	}
}

// WithRetryPolicy configures retries for read methods. A zero policy disables retries.
func WithRetryPolicy(policy RetryPolicy) ClientOption {
	return func(config *clientConfig) error {
		if policy.MaxRetries < 0 || policy.MinWait < 0 || policy.MaxWait < policy.MinWait {
			return errors.New("invalid HTTP retry policy")
		}
		config.retry = policy
		return nil
	}
}
