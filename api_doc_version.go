package yuque

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

// DocVersion describes a published version of a document.
type DocVersion struct {
	ID        int64     `json:"id"`
	DocID     int64     `json:"doc_id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	User      *User     `json:"user,omitempty"`
}

// DocVersionDetail includes the contents of a historical version.
type DocVersionDetail struct {
	DocVersion
	Format   DocFormat `json:"format"`
	Body     string    `json:"body"`
	BodyHTML string    `json:"body_html"`
	BodyMD   string    `json:"body_md"`
	BodyASL  string    `json:"body_asl"`
	Diff     string    `json:"diff"`
}

// GetDocVersions returns up to 100 published versions, newest first.
func (s *docService) GetDocVersions(ctx context.Context, docID any, opts ...RequestOption) ([]*DocVersion, *Response, error) {
	value, err := parseID(docID)
	if err != nil {
		return nil, nil, err
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, nil, err
	}
	request := struct {
		DocID int64 `url:"doc_id"`
	}{id}
	return execute[[]*DocVersion](ctx, s.client, http.MethodGet, "doc_versions", request, opts)
}

// GetDocVersion returns the content of an individual published version.
func (s *docService) GetDocVersion(ctx context.Context, versionID any, opts ...RequestOption) (*DocVersionDetail, *Response, error) {
	id, err := pathID(versionID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*DocVersionDetail](ctx, s.client, http.MethodGet, "doc_versions/"+id, nil, opts)
}
