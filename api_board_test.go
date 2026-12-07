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
			assert.Equal(t, "src-1", r.URL.Query().Get("src"))
			assert.Equal(t, "42", r.URL.Query().Get("doc_id"))
		case http.MethodPost:
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"url":"`+docURL+`","type":"mindmap","dsl":"Root","insert_after_lake_id":"node-1"}`, string(body))
		case http.MethodPut:
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"doc_id":42,"src":"src-1","dsl":{"cells":[]}}`, string(body))
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		const body = `{"data":{"doc_id":42,"board":{"page_ref":{"src":"src-1"},"resource":{"id":null},"dsl":{"cells":[]},"summary":{"cell_count":0}}}}`
		fmt.Fprint(w, body) //nolint:errcheck
	}))

	service := client.BoardService
	got, _, err := service.GetBoard(ctx, &GetBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, Source: "src-1",
	})
	require.NoError(t, err)
	assert.Equal(t, int64(42), got.DocID)
	assert.Nil(t, got.Board.Resource.ID)

	created, _, err := service.CreateBoard(ctx, &CreateBoardRequest{
		BoardDocument: BoardDocument{URL: docURL}, Type: BoardTypeMindMap,
		DSL: "Root", InsertAfterLakeID: "node-1",
	})
	require.NoError(t, err)
	assert.Equal(t, "src-1", created.Board.PageRef.Source)

	updated, _, err := service.UpdateBoard(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, Source: created.Board.PageRef.Source,
		DSL: created.Board.DSL,
	})
	require.NoError(t, err)
	assert.Zero(t, updated.Board.Summary.CellCount)
}

func TestBoardService_ValidatesExclusiveFields(t *testing.T) {
	var service boardService
	_, _, err := service.GetBoard(ctx, &GetBoardRequest{
		BoardDocument: BoardDocument{DocID: 42, URL: "https://www.yuque.com/team/book/doc"}, Source: "src-1",
	})
	require.ErrorContains(t, err, "doc_id")

	_, _, err = service.UpdateBoard(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, Source: "src-1", Text: new("Root"), DSL: json.RawMessage(`{}`),
	})
	require.ErrorContains(t, err, "either board text or a JSON DSL object")

	_, _, err = service.UpdateBoard(ctx, &UpdateBoardRequest{
		BoardDocument: BoardDocument{DocID: 42}, Source: "src-1", DSL: json.RawMessage(`[]`),
	})
	require.ErrorContains(t, err, "must be a JSON object")
}
