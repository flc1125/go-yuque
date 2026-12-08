package yuque

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

const boardsPath = "yfm/boards"

// BoardService manages structured boards in documents.
type BoardService interface {
	// Get fetches a structured board from a document.
	Get(ctx context.Context, request *GetBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error)

	// Create inserts a structured board into a document.
	Create(ctx context.Context, request *CreateBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error)

	// Update replaces the DSL of a structured board in a document.
	Update(ctx context.Context, request *UpdateBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error)
}

type boardService struct {
	client *Client
}

type BoardType string

const (
	BoardTypeMindMap             BoardType = "mindmap"
	BoardTypeFlowchart           BoardType = "flowchart"
	BoardTypeArchitectureDiagram BoardType = "architecturediagram"
)

// BoardDocument identifies the document by ID or URL.
type BoardDocument struct {
	DocID int64  `json:"doc_id,omitempty" url:"doc_id,omitempty"`
	URL   string `json:"url,omitempty" url:"url,omitempty"`
}

func (d BoardDocument) validateDocument() error {
	if d.DocID < 0 || (d.DocID == 0) == (d.URL == "") {
		return errors.New("specify either a positive doc_id or a document url")
	}
	return nil
}

type GetBoardRequest struct {
	BoardDocument

	// ResourceID is the raw board resource ID returned in Board.Resource.ID.
	ResourceID string `url:"resource_id"`
}

type CreateBoardRequest struct {
	BoardDocument
	Type              BoardType `json:"type"`
	DSL               string    `json:"dsl"`
	InsertAfterLakeID string    `json:"insert_after_lake_id,omitempty"`
}

type UpdateBoardRequest struct {
	BoardDocument

	// ResourceID is the raw board resource ID returned in Board.Resource.ID.
	ResourceID string `json:"resource_id"`
	// Supply Text for the textual DSL or DSL for a JSON object.
	Text *string         `json:"text,omitempty"`
	DSL  json.RawMessage `json:"dsl,omitempty"`
}

type BoardResponse struct {
	DocID     int64     `json:"doc_id"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	Board     *Board    `json:"board,omitempty"`
}

type Board struct {
	PageRef  *BoardPageRef   `json:"page_ref,omitempty"`
	Resource *BoardResource  `json:"resource,omitempty"`
	DSL      json.RawMessage `json:"dsl,omitempty"`
	Summary  *BoardSummary   `json:"summary,omitempty"`
}

type BoardPageRef struct {
	Source string `json:"src"`
}

type BoardResource struct {
	ID   *string `json:"id"`
	Kind string  `json:"kind"`
}

type BoardSummary struct {
	CellCount   int            `json:"cell_count"`
	TypeCounts  map[string]int `json:"type_counts,omitempty"`
	ShapeCounts map[string]int `json:"shape_counts,omitempty"`
	HasViewport bool           `json:"has_viewport"`
	HasSearch   bool           `json:"has_search"`
}

func (s *boardService) Get(ctx context.Context, request *GetBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error) {
	if request == nil || request.ResourceID == "" {
		return nil, nil, errors.New("board resource ID is required")
	}
	if err := request.validateDocument(); err != nil {
		return nil, nil, err
	}
	query := struct {
		GetBoardRequest
		ResourceType string `url:"resource_type"`
	}{GetBoardRequest: *request, ResourceType: "board"}
	return execute[*BoardResponse](ctx, s.client, http.MethodGet, boardsPath, query, opts)
}

func (s *boardService) Create(ctx context.Context, request *CreateBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("board creation request is required")
	}
	if err := request.validateDocument(); err != nil {
		return nil, nil, err
	}
	switch request.Type {
	case BoardTypeMindMap, BoardTypeFlowchart, BoardTypeArchitectureDiagram:
	default:
		return nil, nil, errors.New("board type must be mindmap, flowchart, or architecturediagram")
	}
	return execute[*BoardResponse](ctx, s.client, http.MethodPost, boardsPath, request, opts)
}

func (s *boardService) Update(ctx context.Context, request *UpdateBoardRequest, opts ...RequestOption) (*BoardResponse, *Response, error) {
	if request == nil || request.ResourceID == "" {
		return nil, nil, errors.New("board resource ID is required")
	}
	if err := request.validateDocument(); err != nil {
		return nil, nil, err
	}
	hasDSL := len(request.DSL) > 0
	hasText := request.Text != nil
	if hasText == hasDSL {
		return nil, nil, errors.New("specify either board text or a JSON DSL object")
	}
	dsl := bytes.TrimSpace(request.DSL)
	if hasDSL && (!bytes.HasPrefix(dsl, []byte("{")) || !json.Valid(dsl)) {
		return nil, nil, errors.New("board dsl must be a JSON object")
	}
	return execute[*BoardResponse](ctx, s.client, http.MethodPut, boardsPath, request, opts)
}
