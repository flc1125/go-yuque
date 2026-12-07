package yuque

import (
	"context"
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
		opt  ClientOption
	}{
		{"relative base URL", WithBaseURL("api/v2/")},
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
	_, resp, err := client.UserService.Hello(ctx)
	require.ErrorIs(t, err, ErrUnsafeRedirect)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusFound, resp.StatusCode)
	assert.False(t, forwarded.Load())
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
	_, _, err = retrying.UserService.Hello(ctx)
	require.NoError(t, err)
	assert.Equal(t, int32(2), calls.Load())
	assert.Nil(t, custom.CheckRedirect)
	assert.Nil(t, custom.Transport)
	assert.Equal(t, time.Second, retrying.httpClient.Timeout)
}

func TestClient_UsesConfiguredTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(apiToken, WithBaseURL(server.URL), WithTimeout(50*time.Millisecond))
	require.NoError(t, err)
	_, _, err = client.UserService.Hello(ctx)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
