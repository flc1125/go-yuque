package yuque

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/go-querystring/query"
)

const (
	defaultBaseURL   = "https://www.yuque.com/api/v2/"
	defaultUserAgent = "go-yuque"
)

var defaultHTTPClient = &http.Client{
	Transport: readRetryTransport{reads: NewRetryableHTTPClient().Transport},
}

type Client struct {
	// baseURL for API requests.
	baseURL *url.URL

	// token used for authentication
	token string

	// userAgent used for HTTP requests
	userAgent string

	// httpClient is the HTTP client used to communicate with the API.
	httpClient *http.Client

	// Services provide access to the different parts of the Yuque API.
	UserService      *userService
	GroupService     *groupService
	SearchService    *searchService
	RepoService      *repoService
	DocService       *docService
	NoteService      *noteService
	BoardService     *boardService
	StatisticService *statisticService
}

// NewClient returns a new Yuque API client authenticated with a token.
func NewClient(token string, opts ...ClientOption) (*Client, error) {
	return newClient(append(opts, WithToken(token))...)
}

func newClient(opts ...ClientOption) (*Client, error) {
	c := &Client{
		userAgent:  defaultUserAgent,
		httpClient: defaultHTTPClient,
	}
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	// setup
	if err := c.setup(); err != nil {
		return nil, err
	}

	// services
	c.UserService = &userService{c}
	c.GroupService = &groupService{c}
	c.SearchService = &searchService{c}
	c.RepoService = &repoService{c}
	c.DocService = &docService{c}
	c.NoteService = &noteService{c}
	c.BoardService = &boardService{c}
	c.StatisticService = &statisticService{c}

	return c, nil
}

// setup sets up the client for API requests.
func (c *Client) setup() error {
	if c.baseURL == nil {
		if err := c.setBaseURL(defaultBaseURL); err != nil {
			return err
		}
	}

	return nil
}

// setBaseURL sets the base URL for API requests to a custom endpoint.
func (c *Client) setBaseURL(urlStr string) error {
	baseURL, err := url.Parse(urlStr)
	if err != nil {
		return err
	}

	if !strings.HasSuffix(baseURL.Path, "/") {
		baseURL.Path += "/"
		if baseURL.RawPath != "" {
			baseURL.RawPath += "/"
		}
	}

	c.baseURL = baseURL

	return nil
}

func (c *Client) NewRequest(ctx context.Context, method, path string, data any, opts []RequestOption) (*http.Request, error) { //nolint:lll
	u := *c.baseURL
	unescaped, err := url.PathUnescape(path)
	if err != nil {
		return nil, err
	}

	// Set the encoded path data
	u.RawPath = c.baseURL.EscapedPath() + path
	u.Path = c.baseURL.Path + unescaped

	// Create a request specific headers map.
	reqHeaders := make(http.Header)
	reqHeaders.Set("Accept", "application/json")

	if c.userAgent != "" {
		reqHeaders.Set("User-Agent", c.userAgent)
	}

	var body io.Reader
	switch {
	case method == http.MethodPatch || method == http.MethodPost || method == http.MethodPut:
		reqHeaders.Set("Content-Type", "application/json")

		if data != nil {
			b, err := json.Marshal(data)
			if err != nil {
				return nil, err
			}
			body = bytes.NewReader(b)
		}
	case data != nil:
		q, err := query.Values(data)
		if err != nil {
			return nil, err
		}
		u.RawQuery = q.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}

	// Token authentication
	if c.token != "" {
		req.Header.Set("X-Auth-Token", c.token)
	}

	// Set the request specific headers.
	maps.Copy(req.Header, reqHeaders)

	// Apply request options
	for _, opt := range opts {
		if err := opt(req); err != nil {
			return nil, err
		}
	}

	return req, nil
}

func (c *Client) Do(req *http.Request, v any) (*Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()              //nolint:errcheck
	defer io.Copy(io.Discard, resp.Body) //nolint:errcheck

	var rawBody RawBody
	result := &Response{Response: resp, rawBody: &rawBody}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return result, decodeErrorResponse(resp, &rawBody)
	}
	if resp.StatusCode == http.StatusNoContent {
		return result, nil
	}

	if err := json.NewDecoder(resp.Body).Decode(&rawBody); err != nil {
		return result, err
	}

	if v != nil {
		if err := json.Unmarshal(rawBody.Data, v); err != nil {
			return result, err
		}
	}

	return result, nil
}

func execute[T any](ctx context.Context, client *Client, method, path string, data any, opts []RequestOption) (T, *Response, error) {
	var result T
	req, err := client.NewRequest(ctx, method, path, data, opts)
	if err != nil {
		return result, nil, err
	}

	resp, err := client.Do(req, &result)
	if err != nil {
		var zero T
		return zero, resp, err
	}

	return result, resp, nil
}
