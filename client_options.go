package yuque

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL   = "https://www.yuque.com/api/v2/"
	defaultUserAgent = "go-yuque"
)

type config struct {
	baseURL    *url.URL
	userAgent  string
	httpClient *http.Client
	timeout    *time.Duration
	retry      RetryPolicy
}

func newConfig(opts ...Option) (*config, error) {
	cfg := &config{
		userAgent: defaultUserAgent,
		retry:     RetryPolicy{MaxRetries: 4, MinWait: time.Second, MaxWait: 30 * time.Second},
	}
	if err := WithBaseURL(defaultBaseURL).apply(cfg); err != nil {
		return nil, err
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("nil client option")
		}
		if err := opt.apply(cfg); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// Option configures a Yuque client.
type Option interface {
	apply(*config) error
}

type optionFunc func(*config) error

func (f optionFunc) apply(cfg *config) error {
	return f(cfg)
}

// WithBaseURL sets the full Yuque API base URL, including /api/v2/ on hosted spaces.
func WithBaseURL(value string) Option {
	return optionFunc(func(cfg *config) error {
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
		cfg.baseURL = endpoint
		return nil
	})
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(userAgent string) Option {
	return optionFunc(func(cfg *config) error {
		cfg.userAgent = userAgent
		return nil
	})
}

// WithHTTPClient supplies HTTP settings and a transport. The SDK copies the client.
func WithHTTPClient(client *http.Client) Option {
	return optionFunc(func(cfg *config) error {
		if client == nil {
			return errors.New("HTTP client is required")
		}
		cfg.httpClient = client
		return nil
	})
}

// WithTimeout sets the time limit for an entire request, including retries.
// Use zero to rely on the request context alone.
func WithTimeout(timeout time.Duration) Option {
	return optionFunc(func(cfg *config) error {
		if timeout < 0 {
			return errors.New("HTTP timeout cannot be negative")
		}
		cfg.timeout = &timeout
		return nil
	})
}

// WithRetryPolicy configures retries for read methods. A zero policy disables retries.
func WithRetryPolicy(policy RetryPolicy) Option {
	return optionFunc(func(cfg *config) error {
		if policy.MaxRetries < 0 || policy.MinWait < 0 || policy.MaxWait < policy.MinWait {
			return errors.New("invalid HTTP retry policy")
		}
		cfg.retry = policy
		return nil
	})
}
