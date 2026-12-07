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
			name: "insert title", bookID: RepoByID(42), path: "/repos/42/toc",
			req: UpdateTOCRequest{
				Action: TOCActionPrepend, ActionMode: TOCActionModeChild,
				TargetUUID: "parent", Type: TOCTypeTitle, Title: new("Guides"),
			},
			body: `{"action":"prependNode","action_mode":"child","target_uuid":"parent","type":"TITLE","title":"Guides"}`,
		},
		{
			name: "append link", bookID: RepoByID(42), path: "/repos/42/toc",
			req: UpdateTOCRequest{
				Action: TOCActionAppend, ActionMode: TOCActionModeSibling,
				TargetUUID: "anchor", Type: TOCTypeLink, Title: new("Guide"), URL: new("https://example.com"),
			},
			body: `{"action":"appendNode","action_mode":"sibling","target_uuid":"anchor","type":"LINK","title":"Guide","url":"https://example.com"}`,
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

func TestRepoService_RejectsInvalidTOCUpdates(t *testing.T) {
	tests := []struct {
		name    string
		request *UpdateTOCRequest
		want    string
	}{
		{"missing request", nil, "request is required"},
		{"invalid action mode", &UpdateTOCRequest{Action: TOCActionAppend}, "action_mode"},
		{"unknown action", &UpdateTOCRequest{Action: "replaceNode", ActionMode: TOCActionModeChild}, "invalid TOC action"},
		{"missing document IDs", &UpdateTOCRequest{
			Action: TOCActionAppend, ActionMode: TOCActionModeChild, Type: TOCTypeDoc,
		}, "doc_ids"},
		{"missing title", &UpdateTOCRequest{
			Action: TOCActionAppend, ActionMode: TOCActionModeChild, Type: TOCTypeTitle,
		}, "title is required"},
		{"missing link URL", &UpdateTOCRequest{
			Action: TOCActionAppend, ActionMode: TOCActionModeChild, Type: TOCTypeLink, Title: new("Guide"),
		}, "title and url"},
		{"unknown node type", &UpdateTOCRequest{
			Action: TOCActionAppend, ActionMode: TOCActionModeChild, Type: "FOLDER",
		}, "invalid TOC node type"},
		{"unsupported sibling creation", &UpdateTOCRequest{
			Action: TOCActionPrepend, ActionMode: TOCActionModeSibling, Type: TOCTypeTitle, Title: new("Guides"),
		}, "only supports child mode"},
		{"missing move target", &UpdateTOCRequest{
			Action: TOCActionAppend, ActionMode: TOCActionModeChild, NodeUUID: "node",
		}, "target_uuid"},
		{"missing node to remove", &UpdateTOCRequest{
			Action: TOCActionRemove, ActionMode: TOCActionModeChild,
		}, "node_uuid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("invalid TOC update reached the server: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
			}))
			nodes, response, err := client.Repos.UpdateTOC(t.Context(), RepoByID(42), tt.request)
			require.ErrorContains(t, err, tt.want)
			assert.Nil(t, nodes)
			assert.Nil(t, response)
		})
	}
}
