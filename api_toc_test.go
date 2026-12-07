package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocService_UpdateTOCs(t *testing.T) {
	tests := []struct {
		name   string
		bookID RepoRef
		path   string
		req    UpdateTOCRequest
		body   string
	}{
		{
			name: "batch attach", bookID: RepoBySlug("team", "book"), path: "/repos/team/book/toc",
			req: UpdateTOCRequest{
				Action: TOCActionAppend, ActionMode: TOCActionModeChild,
				TargetUUID: "parent", DocIDs: []int64{12, 13}, Type: TOCTypeDoc, Visible: new(0),
			},
			body: `{"action":"appendNode","action_mode":"child","target_uuid":"parent","doc_ids":[12,13],"type":"DOC","visible":0}`,
		},
		{
			name: "move", bookID: RepoByID(42), path: "/repos/42/toc",
			req: UpdateTOCRequest{
				Action: TOCActionPrepend, ActionMode: TOCActionModeSibling, TargetUUID: "anchor", NodeUUID: "node",
			},
			body: `{"action":"prependNode","action_mode":"sibling","target_uuid":"anchor","node_uuid":"node"}`,
		},
		{
			name: "edit link", bookID: RepoByID(42), path: "/repos/42/toc",
			req: UpdateTOCRequest{
				Action: TOCActionEdit, ActionMode: TOCActionModeSibling, NodeUUID: "node",
				Type: TOCTypeLink, Title: new("Guide"), URL: new("https://example.com"), OpenWindow: new(0),
			},
			body: `{"action":"editNode","action_mode":"sibling","node_uuid":"node","type":"LINK","title":"Guide","url":"https://example.com","open_window":0}`,
		},
		{
			name: "remove", bookID: RepoByID(42), path: "/repos/42/toc",
			req:  UpdateTOCRequest{Action: TOCActionRemove, ActionMode: TOCActionModeChild, NodeUUID: "node"},
			body: `{"action":"removeNode","action_mode":"child","node_uuid":"node"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, tt.path, r.URL.Path)
				var body json.RawMessage
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.JSONEq(t, tt.body, string(body))
				fmt.Fprint(w, `{"data":[{"type":"DOC","id":"12","doc_id":"12"},{"type":"TITLE","id":"","doc_id":""}]}`) //nolint:errcheck
			}))
			nodes, _, err := client.Repos.UpdateTOC(ctx, tt.bookID, &tt.req)
			require.NoError(t, err)
			require.Len(t, nodes, 2)
			assert.Equal(t, int64(12), nodes[0].ID)
			assert.Equal(t, int64(12), nodes[0].DocID)
			assert.Zero(t, nodes[1].DocID)
		})
	}
}

func TestDocService_RejectsIncompleteTOCUpdate(t *testing.T) {
	var service RepoService
	_, _, err := service.UpdateTOC(ctx, RepoByID(42), &UpdateTOCRequest{
		Action: TOCActionAppend, ActionMode: TOCActionModeChild, Type: TOCTypeDoc,
	})
	require.ErrorContains(t, err, "doc_ids")

	_, _, err = service.UpdateTOC(ctx, RepoByID(42), &UpdateTOCRequest{
		Action: TOCActionRemove, ActionMode: TOCActionModeChild,
	})
	require.ErrorContains(t, err, "node_uuid")
}
