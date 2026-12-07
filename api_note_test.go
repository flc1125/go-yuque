package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoteService_Routes(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /notes":
			assert.Equal(t, "0", r.URL.Query().Get("status"))
			assert.Equal(t, "2", r.URL.Query().Get("page"))
			assert.Equal(t, "10", r.URL.Query().Get("limit"))
			fmt.Fprint(w, `{"data":{"pin_notes":[{"id":2}],"notes":[{"id":3}],"has_more":true}}`) //nolint:errcheck
		case "POST /notes":
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"body":"# Title"}`, string(body))
			fmt.Fprint(w, `{"success":true,"data":{"id":3,"slug":"title","note_url":"https://www.yuque.com/example/title"}}`) //nolint:errcheck
		case "GET /notes/3":
			fmt.Fprint(w, `{"data":{"id":3,"content":{"source":"# Title"},"deleted_at":null}}`) //nolint:errcheck
		case "PUT /notes/3":
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"source":"new","html":"<p>new</p>","abstract":"new","status":0}`, string(body))
			fmt.Fprint(w, `{"data":{"data":{"id":3,"content":{"source":"new"}}}}`) //nolint:errcheck
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	service := client.Notes
	page, _, err := service.List(ctx, &ListNotesOptions{Status: new(0), Page: new(2), Limit: new(10)})
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	require.Len(t, page.Pinned, 1)
	assert.Equal(t, new(true), page.HasMore)

	created, _, err := service.Create(ctx, CreateNoteRequest{Body: "# Title"})
	require.NoError(t, err)
	assert.Equal(t, page.Items[0].ID, created.ID)

	note, _, err := service.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "# Title", note.Content.Source)
	assert.Nil(t, note.DeletedAt)

	note, _, err = service.Update(ctx, note.ID, &UpdateNoteRequest{
		Source: "new", HTML: "<p>new</p>", Abstract: "new", Status: new(0),
	})
	require.NoError(t, err)
	assert.Equal(t, "new", note.Content.Source)
}

func TestNoteService_RejectsMissingUpdatedNote(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"data":{"data":null}}`) //nolint:errcheck
	}))
	note, resp, err := client.Notes.Update(ctx, 3, &UpdateNoteRequest{})
	require.ErrorIs(t, err, ErrInvalidResponse)
	require.NotNil(t, resp)
	assert.Nil(t, note)
}
