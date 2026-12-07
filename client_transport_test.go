package yuque

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_ValidatesOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  Option
	}{
		{"relative base URL", WithBaseURL("api/v2/")},
		{"malformed URL escape", WithBaseURL("https://example.invalid/api%zz")},
		{"unsupported scheme", WithBaseURL("ftp://example.invalid")},
		{"embedded credentials", WithBaseURL("https://example:example@example.invalid")},
		{"nil HTTP client", WithHTTPClient(nil)},
		{"negative timeout", WithTimeout(-1)},
		{"invalid retry bounds", WithRetryPolicy(RetryPolicy{MinWait: time.Second})},
		{"nil option", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewClient(apiToken, tt.opt)
			require.Error(t, err)
		})
	}
}

func TestClient_BlocksCrossOriginRedirectDuringReadRetries(t *testing.T) {
	var forwarded atomic.Bool
	secondary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		forwarded.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(secondary.Close)

	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, secondary.URL, http.StatusFound)
	}))
	t.Cleanup(primary.Close)

	client, err := NewClient(apiToken, WithBaseURL(primary.URL))
	require.NoError(t, err)
	_, resp, err := client.Users.Ping(ctx)
	require.ErrorIs(t, err, ErrUnsafeRedirect)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusFound, resp.StatusCode)
	assert.False(t, forwarded.Load())
}

func TestClient_SameOriginReadRedirect(t *testing.T) {
	redirectRejected := errors.New("rejected by custom redirect policy")
	for _, tt := range []struct {
		name          string
		checkRedirect func(*http.Request, []*http.Request) error
	}{
		{"default policy follows redirect", nil},
		{"custom policy rejects redirect", func(*http.Request, []*http.Request) error {
			return redirectRejected
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var redirected atomic.Int32
			mux := http.NewServeMux()
			mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "/redirected", http.StatusFound)
			})
			mux.HandleFunc("/redirected", func(w http.ResponseWriter, r *http.Request) {
				redirected.Add(1)
				assert.Equal(t, apiToken, r.Header.Get("X-Auth-Token"))
				assert.Equal(t, "yuque-test-agent", r.UserAgent())
				fmt.Fprint(w, successResponse) //nolint:errcheck
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			client, err := NewClient(apiToken,
				WithBaseURL(server.URL),
				WithHTTPClient(&http.Client{CheckRedirect: tt.checkRedirect}),
				WithUserAgent("yuque-test-agent"),
			)
			require.NoError(t, err)

			_, response, err := client.Users.Ping(t.Context())
			require.NotNil(t, response)
			if tt.checkRedirect != nil {
				require.ErrorIs(t, err, redirectRejected)
				assert.Equal(t, http.StatusFound, response.StatusCode)
				assert.Zero(t, redirected.Load())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, response.StatusCode)
			assert.Equal(t, int32(1), redirected.Load())
		})
	}
}

func TestClient_DoesNotReplayWriteOnRedirect(t *testing.T) {
	var redirected atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/redirected", func(w http.ResponseWriter, _ *http.Request) {
		redirected.Add(1)
		fmt.Fprint(w, successResponse) //nolint:errcheck
	})
	client := newTestClient(t, mux)

	note, response, err := client.Notes.Create(t.Context(), CreateNoteRequest{Body: "example"})
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Nil(t, note)
	assert.Equal(t, http.StatusTemporaryRedirect, apiErr.StatusCode)
	require.NotNil(t, response)
	assert.Equal(t, "/redirected", response.Header.Get("Location"))
	assert.Zero(t, redirected.Load())
}

func TestClient_RetriesReadsUsingCustomClient(t *testing.T) {
	var calls atomic.Int32
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, apiToken, r.Header.Get("X-Auth-Token"))
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, successResponse) //nolint:errcheck
	}))
	custom := &http.Client{Timeout: time.Second}
	retrying, err := NewClient(apiToken, WithBaseURL(client.baseURL.String()),
		WithHTTPClient(custom), WithRetryPolicy(RetryPolicy{MaxRetries: 1}))
	require.NoError(t, err)
	_, _, err = retrying.Users.Ping(ctx)
	require.NoError(t, err)
	assert.Equal(t, int32(2), calls.Load())
	assert.Nil(t, custom.CheckRedirect)
	assert.Nil(t, custom.Transport)
	assert.Equal(t, time.Second, retrying.httpClient.Timeout)
}

func TestClient_ReturnsLastRateLimitResponseAfterRetries(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		count := calls.Add(1)
		w.Header().Set("Retry-After", "0")
		w.Header().Set("X-Request-Id", fmt.Sprint(count))
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"status":429,"info":"rate limit exceeded"}`) //nolint:errcheck
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(apiToken, WithBaseURL(server.URL), WithRetryPolicy(RetryPolicy{MaxRetries: 1}))
	require.NoError(t, err)

	result, response, err := client.Users.Ping(t.Context())
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Nil(t, result)
	assert.Equal(t, int32(2), calls.Load())
	assert.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
	assert.Equal(t, "429", apiErr.Code)
	assert.Equal(t, "rate limit exceeded", apiErr.Message)
	require.NotNil(t, response)
	assert.Equal(t, "2", response.Header.Get("X-Request-Id"))
	assert.Equal(t, "0", response.Header.Get("Retry-After"))
}

func TestClient_ReturnsRateLimitResponseWhenRetryAfterExceedsTimeout(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"code":"rate_limited","message":"rate limit exceeded"}`) //nolint:errcheck
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(apiToken, WithBaseURL(server.URL), WithTimeout(2*time.Second))
	require.NoError(t, err)

	result, response, err := client.Users.Ping(t.Context())
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Nil(t, result)
	assert.Equal(t, int32(1), calls.Load())
	assert.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
	assert.Equal(t, "rate_limited", apiErr.Code)
	require.NotNil(t, response)
	assert.Equal(t, http.StatusTooManyRequests, response.StatusCode)
	assert.Equal(t, "60", response.Header.Get("Retry-After"))
}

func TestClient_UsesConfiguredTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(apiToken, WithBaseURL(server.URL), WithTimeout(50*time.Millisecond))
	require.NoError(t, err)
	_, _, err = client.Users.Ping(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
