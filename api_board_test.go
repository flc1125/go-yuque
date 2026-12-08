package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBoardService_Routes(t *testing.T) {
	const docURL = "https://www.yuque.com/team/book/doc"
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/yfm/boards", r.URL.Path)
		switch r.Method {
		case http.MethodGet:
			assert.Equal(t, "board", r.URL.Query().Get("resource_type"))
			assert.Equal(t, "resource-1", r.URL.Query().Get("resource_id"))
			assert.False(t, r.URL.Query().Has("src"))
			assert.Equal(t, "42", r.URL.Query().Get("doc_id"))
		case http.MethodPost:
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"url":"`+docURL+`","type":"mindmap","dsl":"Root","insert_after_lake_id":"node-1"}`, string(body))
			const created = `{"data":{"doc_id":42,"board":{"page_ref":{"src":"board://resource-1"},"resource":{"id":"resource-1"},"dsl":{"cells":[]}}}}`
			fmt.Fprint(w, created) //nolint:errcheck
			return
		case http.MethodPut:
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"doc_id":42,"resource_id":"resource-1","dsl":{"cells":[]}}`, string(body))
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		const body = `{"data":{"doc_id":42,"board":{"page_ref":{"src":"board://resource-1"},"resource":{"id":null},"dsl":{"cells":[]},"summary":{"cell_count":0}}}}`
		fmt.Fprint(w, body) //nolint:errcheck
	}))

	service := client.Boards
	got, _, err := service.Get(ctx, &GetBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, ResourceID: "resource-1",
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), got.DocID)
	assert.Nil(t, got.Board.Resource.ID)

	created, _, err := service.Create(ctx, &CreateBoardRequest{
		BoardDocument: BoardDocument{URL: docURL}, Type: BoardTypeMindMap,
		DSL: "Root", InsertAfterLakeID: "node-1",
	})
	require.NoError(t, err)
	assert.Equal(t, "board://resource-1", created.Board.PageRef.Source)
	require.NotNil(t, created.Board.Resource.ID)
	assert.Equal(t, "resource-1", *created.Board.Resource.ID)

	updated, _, err := service.Update(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, ResourceID: *created.Board.Resource.ID,
		DSL: created.Board.DSL,
	})
	require.NoError(t, err)
	assert.Zero(t, updated.Board.Summary.CellCount)
}

func TestBoardService_RequiresResourceID(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid board request reached the server: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusBadRequest)
	}))

	document := BoardDocument{DocID: 42}
	for _, tt := range []struct {
		name   string
		get    *GetBoardRequest
		update *UpdateBoardRequest
	}{
		{"nil request", nil, nil},
		{
			name:   "empty resource ID",
			get:    &GetBoardRequest{BoardDocument: document},
			update: &UpdateBoardRequest{BoardDocument: document, Text: new("- Root")},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result, response, err := client.Boards.Get(t.Context(), tt.get)
			require.ErrorContains(t, err, "board resource ID is required")
			assert.Nil(t, result)
			assert.Nil(t, response)

			result, response, err = client.Boards.Update(t.Context(), tt.update)
			require.ErrorContains(t, err, "board resource ID is required")
			assert.Nil(t, result)
			assert.Nil(t, response)
		})
	}
}

func TestBoardService_ValidatesExclusiveFields(t *testing.T) {
	var service boardService
	_, _, err := service.Get(ctx, &GetBoardRequest{
		BoardDocument: BoardDocument{DocID: 42, URL: "https://www.yuque.com/team/book/doc"}, ResourceID: "resource-1",
	})
	require.ErrorContains(t, err, "doc_id")

	_, _, err = service.Update(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, ResourceID: "resource-1", Text: new("Root"), DSL: json.RawMessage(`{}`),
	})
	require.ErrorContains(t, err, "either board text or a JSON DSL object")

	_, _, err = service.Update(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, ResourceID: "resource-1", DSL: json.RawMessage(`[]`),
	})
	require.ErrorContains(t, err, "must be a JSON object")
}
