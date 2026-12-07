package yuque

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	apiToken        = "yuque-token"
	successResponse = `{
  "status": 1,
  "data": {},
  "info": "success"
}`
)

var ctx = context.Background()

func newTestClient(t *testing.T, handler http.Handler) *Client {
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := NewClient(
		apiToken,
		WithBaseURL(srv.URL),
		WithRetryPolicy(RetryPolicy{}),
	)
	assert.NoError(t, err)

	return client
}

func loadData(t *testing.T, filepath string) []byte {
	content, err := os.ReadFile(filepath)
	assert.NoError(t, err)
	return content
}

func TestClient_CheckToken(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/__/basic-auth", r.URL.Path)

		// check token
		assert.Equal(t, apiToken, r.Header.Get("X-Auth-Token"))

		//nolint: errcheck
		fmt.Fprint(w, `{
  "status": 1,
  "data": {},
  "info": "success"
}`)
	}))

	req, err := client.newRequest(ctx, http.MethodGet, "__/basic-auth", nil, nil)
	assert.NoError(t, err)

	resp, err := client.do(req, nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestClient_ErrorResponse(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/__/error-response", r.URL.Path)

		w.WriteHeader(http.StatusUnauthorized)

		//nolint: errcheck
		fmt.Fprint(w, `{
  "status": 0,
  "data": {},
  "message": "error"
}`)
	}))

	req, err := client.newRequest(ctx, http.MethodGet, "__/error-response", nil, nil)
	assert.NoError(t, err)

	_, err = client.do(req, nil)
	assert.Error(t, err)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
}

func TestClient_NormalRequest(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/__/normal-request", r.URL.Path)

		// check header
		assert.Equal(t, defaultUserAgent, r.Header.Get("User-Agent"))

		// check token
		assert.Equal(t, apiToken, r.Header.Get("X-Auth-Token"))

		fmt.Fprint(w, successResponse) //nolint: errcheck
	}))

	req, err := client.newRequest(ctx, http.MethodGet, "__/normal-request", nil, nil)
	assert.NoError(t, err)

	resp, err := client.do(req, nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestClient_WithRequestOption(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/__/request-option", r.URL.Path)

		// check header
		assert.Equal(t, "header-value", r.Header.Get("header-name"))
		assert.Equal(t, "headers-value", r.Header.Get("headers-name"))
		assert.Equal(t, "func-value", r.Header.Get("func-name"))
		assert.Contains(t, r.Header.Values("func-name-2"), "func-value-2")
		assert.Contains(t, r.Header.Values("func-name-2"), "func-value-3")
		assert.Equal(t, "test-user-agent", r.Header.Get("User-Agent"))

		// check token
		assert.Equal(t, apiToken, r.Header.Get("X-Auth-Token"))

		fmt.Fprint(w, successResponse) //nolint: errcheck
	}))

	req, err := client.newRequest(ctx, http.MethodGet, "__/request-option", nil, []RequestOption{
		WithRequestHeader("header-name", "header-value"),
		WithRequestHeaders(map[string]string{
			"headers-name": "headers-value",
		}),
		WithRequestHeaderFunc(func(header http.Header) {
			header.Set("func-name", "func-value")
			header.Add("func-name-2", "func-value-2")
			header.Add("func-name-2", "func-value-3")
		}),
		WithRequestUserAgent("test-user-agent"),
	})
	assert.NoError(t, err)

	resp, err := client.do(req, nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestClient_RejectsInvalidRequestOptions(t *testing.T) {
	tests := []struct {
		name   string
		option RequestOption
		want   string
	}{
		{"nil option", nil, "nil request option"},
		{"nil header callback", WithRequestHeaderFunc(nil), "request header callback is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				t.Error("invalid request option reached the server")
				w.WriteHeader(http.StatusBadRequest)
			}))
			result, response, err := client.Users.Ping(t.Context(), tt.option)
			require.ErrorContains(t, err, tt.want)
			assert.Nil(t, result)
			assert.Nil(t, response)
		})
	}
}

func TestClient_PreservesHTTPResponse(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"empty success", http.StatusNoContent, "", ""},
		{"HTML error", http.StatusForbidden, "<html>Forbidden</html>", "HTTP 403"},
		{"rate limit", http.StatusTooManyRequests, `{"message":"try later"}`, "try later"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.WriteHeader(tt.status)
				if tt.body != "" {
					fmt.Fprint(w, tt.body) //nolint:errcheck
				}
			}))
			t.Cleanup(server.Close)
			client, err := NewClient(apiToken, WithBaseURL(server.URL),
				WithRetryPolicy(RetryPolicy{}))
			require.NoError(t, err)
			req, err := client.newRequest(ctx, http.MethodGet, "test", nil, nil)
			require.NoError(t, err)

			resp, err := client.do(req, nil)
			require.NotNil(t, resp)
			assert.Equal(t, tt.status, resp.StatusCode)
			assert.Equal(t, "0", resp.Header.Get("X-RateLimit-Remaining"))
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
		})
	}
}

func TestClient_DefaultTransportDoesNotRetryWrites(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(apiToken, WithBaseURL(server.URL))
	require.NoError(t, err)

	// A retry would outlive the context and replace the response with a timeout error.
	requestCtx, cancel := context.WithTimeout(ctx, time.Second)
	t.Cleanup(cancel)
	req, err := client.newRequest(requestCtx, http.MethodPost, "test", struct{}{}, nil)
	require.NoError(t, err)

	resp, err := client.do(req, nil)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func mustParseTime(t *testing.T, s string) time.Time {
	ts, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return ts
}
