package yuque

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type TOCType string

const (
	TOCTypeDoc   TOCType = "DOC"
	TOCTypeLink  TOCType = "LINK"
	TOCTypeTitle TOCType = "TITLE"
)

type TOC struct {
	UUID        string  `json:"uuid,omitempty"`         // 节点唯一 ID
	Type        TOCType `json:"type,omitempty"`         // Enum: "DOC" "LINK" "TITLE" 节点类型 (DOC:文档, LINK:外链, TITLE:分组)
	Title       string  `json:"title,omitempty"`        // 节点名称
	URL         string  `json:"url,omitempty"`          // 节点 URL
	Slug        string  `json:"slug,omitempty"`         // Deprecated 节点 URL
	ID          int64   `json:"id,omitempty"`           // Deprecated 文档 ID
	DocID       int64   `json:"doc_id,omitempty"`       // 文档 ID
	Level       int     `json:"level,omitempty"`        // 节点层级
	Depth       int     `json:"depth,omitempty"`        // Deprecated 节点层级
	OpenWindow  int     `json:"open_window,omitempty"`  // 是否在新窗口打开 (0:当前页打开, 1:新窗口打开)
	Visible     int     `json:"visible,omitempty"`      // 是否可见 (0:不可见, 1:可见)
	PrevUUID    string  `json:"prev_uuid,omitempty"`    // 同级前一个节点 uuid
	SiblingUUID string  `json:"sibling_uuid,omitempty"` // 同级后一个节点 uuid
	ChildUUID   string  `json:"child_uuid,omitempty"`   // 子级第一个节点 uuid
	ParentUUID  string  `json:"parent_uuid,omitempty"`  // 父级节点 uuid
}

// UnmarshalJSON accepts integer IDs, decimal strings, and empty placeholder IDs.
func (t *TOC) UnmarshalJSON(data []byte) error {
	type toc TOC
	wire := struct {
		*toc
		ID    json.RawMessage `json:"id"`
		DocID json.RawMessage `json:"doc_id"`
	}{toc: (*toc)(t)}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if err := decodeTOCID(wire.ID, &t.ID); err != nil {
		return fmt.Errorf("decode TOC id: %w", err)
	}
	if err := decodeTOCID(wire.DocID, &t.DocID); err != nil {
		return fmt.Errorf("decode TOC doc_id: %w", err)
	}
	return nil
}

func decodeTOCID(data json.RawMessage, id *int64) error {
	if bytes.Equal(data, []byte(`""`)) {
		*id = 0
		return nil
	}
	return decodeJSONNumber(data, id)
}

// GetTOC returns the flat table of contents for a repository.
func (s *RepoService) GetTOC(ctx context.Context, repository RepoRef, opts ...RequestOption) ([]*TOC, *Response, error) {
	repo, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	nodes, resp, err := execute[[]*TOC](ctx, s.client, http.MethodGet, repo+"/toc", nil, opts)
	if err == nil && nodes == nil {
		nodes = []*TOC{}
	}
	return nodes, resp, err
}

type TOCAction string

const (
	TOCActionAppend  TOCAction = "appendNode"
	TOCActionPrepend TOCAction = "prependNode"
	TOCActionEdit    TOCAction = "editNode"
	TOCActionRemove  TOCAction = "removeNode"
)

type TOCActionMode string

const (
	TOCActionModeSibling TOCActionMode = "sibling"
	TOCActionModeChild   TOCActionMode = "child"
)

// UpdateTOCRequest describes a single operation on the table of contents.
type UpdateTOCRequest struct {
	Action     TOCAction     `json:"action"`
	ActionMode TOCActionMode `json:"action_mode"`
	TargetUUID string        `json:"target_uuid,omitempty"`
	NodeUUID   string        `json:"node_uuid,omitempty"`
	// Deprecated: Use DocIDs to attach one or more documents.
	DocID      *int64  `json:"doc_id,omitempty"`
	DocIDs     []int64 `json:"doc_ids,omitempty"`
	Type       TOCType `json:"type,omitempty"`
	Title      *string `json:"title,omitempty"`
	URL        *string `json:"url,omitempty"`
	OpenWindow *int    `json:"open_window,omitempty"`
	Visible    *int    `json:"visible,omitempty"`
}

// UpdateTOC changes the table of contents and returns the resulting nodes.
// TOCActionRemove removes navigation nodes. The associated documents remain in the repository.
func (s *RepoService) UpdateTOC(ctx context.Context, repository RepoRef, request *UpdateTOCRequest, opts ...RequestOption) ([]*TOC, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("TOC update request is required")
	}
	if err := request.validate(); err != nil {
		return nil, nil, err
	}
	repo, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return execute[[]*TOC](ctx, s.client, http.MethodPut, repo+"/toc", request, opts)
}

func (r *UpdateTOCRequest) validate() error {
	if r.ActionMode != TOCActionModeSibling && r.ActionMode != TOCActionModeChild {
		return errors.New("TOC action_mode must be sibling or child")
	}

	switch r.Action {
	case TOCActionEdit, TOCActionRemove:
		if r.NodeUUID == "" {
			return errors.New("TOC node_uuid is required for editing or removing a node")
		}
		return nil
	case TOCActionAppend, TOCActionPrepend:
		if r.NodeUUID != "" {
			if r.TargetUUID == "" {
				return errors.New("TOC target_uuid is required for moving a node")
			}
			return nil
		}
		return r.validateCreation()
	default:
		return fmt.Errorf("invalid TOC action %q", r.Action)
	}
}

func (r *UpdateTOCRequest) validateCreation() error {
	if r.Action == TOCActionPrepend && r.ActionMode == TOCActionModeSibling {
		return errors.New("TOC prependNode only supports child mode when creating a node")
	}
	switch r.Type {
	case "", TOCTypeDoc:
		if len(r.DocIDs) == 0 && r.DocID == nil {
			return errors.New("TOC doc_ids is required for document nodes")
		}
	case TOCTypeTitle:
		if r.Title == nil {
			return errors.New("TOC title is required for a title node")
		}
	case TOCTypeLink:
		if r.Title == nil || r.URL == nil {
			return errors.New("TOC title and url are required for a link node")
		}
	default:
		return fmt.Errorf("invalid TOC node type %q", r.Type)
	}
	return nil
}
