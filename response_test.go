package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_ReturnsBusinessErrorSeparatelyFromHTTPStatus(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"success":false,"code":"note_failed","message":"note rejected","data":{}}`) //nolint:errcheck
	}))

	note, response, err := client.Notes.Create(ctx, CreateNoteRequest{Body: "body"})
	assert.Nil(t, note)
	require.NotNil(t, response)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusOK, apiErr.StatusCode)
	assert.Equal(t, "note_failed", apiErr.Code)
	assert.Equal(t, "note rejected", apiErr.Message)
}

func TestClient_RejectsMissingRequiredData(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"data":null}`) //nolint:errcheck
	}))
	user, resp, err := client.Users.Me(ctx)
	require.ErrorIs(t, err, ErrInvalidResponse)
	assert.Nil(t, user)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestClient_RejectsMalformedSuccessResponse(t *testing.T) {
	for _, tt := range []struct {
		name   string
		body   string
		target any
	}{
		{"invalid JSON envelope", `{"data":!}`, new(*json.SyntaxError)},
		{"wrong data type", `{"data":[]}`, new(*json.UnmarshalTypeError)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, tt.body) //nolint:errcheck
			}))
			user, response, err := client.Users.Me(t.Context())
			require.ErrorIs(t, err, ErrInvalidResponse)
			require.ErrorAs(t, err, tt.target)
			assert.Nil(t, user)
			require.NotNil(t, response)
			assert.Equal(t, http.StatusOK, response.StatusCode)
		})
	}
}

func TestClient_PreservesDecodeErrorForNonJSONHTTPFailure(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Request-Id", "gateway-request")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, "<html>Bad Gateway</html>") //nolint:errcheck
	}))

	user, response, err := client.Users.Me(t.Context())
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	var decodeErr *json.SyntaxError
	require.ErrorAs(t, err, &decodeErr)
	assert.Equal(t, http.StatusBadGateway, apiErr.StatusCode)
	assert.Equal(t, "Bad Gateway", apiErr.Message)
	assert.Nil(t, user)
	require.NotNil(t, response)
	assert.Equal(t, "gateway-request", response.Header.Get("X-Request-Id"))
}
