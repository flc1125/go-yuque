package yuque

import (
	"context"
	"encoding/json"
	"errors"
)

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
func (r *SearchResult) Document() (*Document, error) {
	if r.Type != SearchTypeDoc || len(r.Target) == 0 {
		return nil, nil
	}
	var doc *Document
	err := json.Unmarshal(r.Target, &doc)
	return doc, err
}

// Repository decodes a repository target. Other result types return a nil repository.
func (r *SearchResult) Repository() (*Repository, error) {
	if r.Type != SearchTypeRepo || len(r.Target) == 0 {
		return nil, nil
	}
	var book *Repository
	err := json.Unmarshal(r.Target, &book)
	return book, err
}

// Search returns results matching the required query and resource type.
func (c *Client) Search(ctx context.Context, request *SearchRequest, opts ...RequestOption) (*Page[*SearchResult], *Response, error) {
	if request == nil || request.Query == "" {
		return nil, nil, errors.New("search query is required")
	}
	if request.Type != SearchTypeDoc && request.Type != SearchTypeRepo {
		return nil, nil, errors.New("search type must be doc or repo")
	}
	return listPage[*SearchResult](ctx, c, "search", request, opts)
}
