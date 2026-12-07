package yuque

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type searchService struct {
	client *Client
}

type SearchType string

const (
	SearchTypeDoc  SearchType = "doc"
	SearchTypeRepo SearchType = "repo"
)

// SearchRequest searches documents or repositories, with 20 results per page.
type SearchRequest struct {
	Query   string     `url:"q"`
	Type    SearchType `url:"type"`
	Scope   string     `url:"scope,omitempty"`
	Page    *int       `url:"page,omitempty"`
	Creator string     `url:"creator,omitempty"`
	// Deprecated: Use Page. This parameter represents a page number.
	Offset *int `url:"offset,omitempty"`
	// Deprecated: Use Creator with the author's login.
	CreatorID *int64 `url:"creatorId,omitempty"`
}

type SearchResult struct {
	ID      int64           `json:"id"`
	Type    SearchType      `json:"type"`
	Title   string          `json:"title"`
	Summary string          `json:"summary"`
	URL     string          `json:"url"`
	Info    string          `json:"info"`
	Target  json.RawMessage `json:"target,omitempty"`
}

// Document decodes a document target. Other result types return a nil document.
func (r *SearchResult) Document() (*Doc, error) {
	if r.Type != SearchTypeDoc || len(r.Target) == 0 {
		return nil, nil
	}
	var doc *Doc
	err := json.Unmarshal(r.Target, &doc)
	return doc, err
}

// Repository decodes a repository target. Other result types return a nil repository.
func (r *SearchResult) Repository() (*Book, error) {
	if r.Type != SearchTypeRepo || len(r.Target) == 0 {
		return nil, nil
	}
	var book *Book
	err := json.Unmarshal(r.Target, &book)
	return book, err
}

type SearchResponse struct {
	Results []*SearchResult
	Meta    *Meta
}

// Search returns results matching the required query and resource type.
func (s *searchService) Search(ctx context.Context, request *SearchRequest, opts ...RequestOption) (*SearchResponse, *Response, error) {
	if request == nil || request.Query == "" {
		return nil, nil, errors.New("search query is required")
	}
	if request.Type != SearchTypeDoc && request.Type != SearchTypeRepo {
		return nil, nil, errors.New("search type must be doc or repo")
	}
	results, resp, err := execute[[]*SearchResult](ctx, s.client, http.MethodGet, "search", request, opts)
	if err != nil {
		return nil, resp, err
	}
	return &SearchResponse{Results: results, Meta: resp.meta()}, resp, nil
}
