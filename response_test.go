package yuque

import (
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

	note, response, err := client.NoteService.CreateNote(ctx, &CreateNoteRequest{Body: "body"})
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
	user, resp, err := client.UserService.GetUser(ctx)
	require.ErrorIs(t, err, ErrInvalidResponse)
	assert.Nil(t, user)
	require.NotNil(t, resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
