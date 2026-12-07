package yuque

import (
	"context"
	"errors"
	"net/http"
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

// ListVersions returns up to 100 published versions, newest first.
func (s *DocService) ListVersions(ctx context.Context, docID int64, opts ...RequestOption) (*Page[*DocVersion], *Response, error) {
	if docID <= 0 {
		return nil, nil, errors.New("document ID must be positive")
	}
	request := struct {
		DocID int64 `url:"doc_id"`
	}{docID}
	return listPage[*DocVersion](ctx, s.client, "doc_versions", request, opts)
}

// GetVersion returns the content of an individual published version.
func (s *DocService) GetVersion(ctx context.Context, versionID int64, opts ...RequestOption) (*DocVersionDetail, *Response, error) {
	id, err := numericSegment(versionID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*DocVersionDetail](ctx, s.client, http.MethodGet, "doc_versions/"+id, nil, opts)
}
