package yuque

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"time"

	"github.com/google/go-querystring/query"
)

const (
	defaultBaseURL   = "https://www.yuque.com/api/v2/"
	defaultUserAgent = "go-yuque"
)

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
	config := clientConfig{
		userAgent: defaultUserAgent,
		retry:     RetryPolicy{MaxRetries: 4, MinWait: time.Second, MaxWait: 30 * time.Second},
	}
	if err := WithBaseURL(defaultBaseURL)(&config); err != nil {
		return nil, err
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("nil client option")
		}
		if err := opt(&config); err != nil {
			return nil, err
		}
	}
	c := &Client{
		baseURL:    config.baseURL,
		token:      token,
		userAgent:  config.userAgent,
		httpClient: config.makeHTTPClient(),
	}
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

func (c *Client) newRequest(ctx context.Context, method, path string, data any, opts []RequestOption) (*http.Request, error) {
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

func (c *Client) do(req *http.Request, result any) (*Response, error) {
	httpResponse, err := c.httpClient.Do(req)
	if httpResponse == nil {
		return nil, err
	}
	response := &Response{StatusCode: httpResponse.StatusCode, Header: httpResponse.Header}
	if err != nil {
		return response, err
	}
	defer httpResponse.Body.Close()                     //nolint:errcheck
	defer io.CopyN(io.Discard, httpResponse.Body, 4096) //nolint:errcheck

	if response.StatusCode == http.StatusNoContent && result == nil {
		return response, nil
	}

	var body envelope
	decodeErr := json.NewDecoder(httpResponse.Body).Decode(&body)
	response.Meta = body.Meta
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return response, body.apiError(response.StatusCode, decodeErr)
	}
	if decodeErr != nil {
		return response, fmt.Errorf("%w: %w", ErrInvalidResponse, decodeErr)
	}
	if body.Success != nil && !*body.Success {
		return response, body.apiError(response.StatusCode, nil)
	}
	if result != nil {
		if len(body.Data) == 0 || bytes.Equal(body.Data, []byte("null")) {
			return response, fmt.Errorf("%w: missing data", ErrInvalidResponse)
		}
		if err := json.Unmarshal(body.Data, result); err != nil {
			return response, fmt.Errorf("%w: decode data: %w", ErrInvalidResponse, err)
		}
	}
	return response, nil
}

func execute[T any](ctx context.Context, client *Client, method, path string, data any, opts []RequestOption) (T, *Response, error) {
	var result T
	req, err := client.newRequest(ctx, method, path, data, opts)
	if err != nil {
		return result, nil, err
	}

	resp, err := client.do(req, &result)
	if err != nil {
		var zero T
		return zero, resp, err
	}

	return result, resp, nil
}
