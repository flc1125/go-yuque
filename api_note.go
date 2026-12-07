package yuque

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type NoteService struct {
	client *Client
}

// Note is a short note owned by the authenticated user.
type Note struct {
	ID               int64        `json:"id"`
	Slug             string       `json:"slug"`
	DocletID         int64        `json:"doclet_id"`
	UserID           int64        `json:"user_id"`
	Content          *NoteContent `json:"content,omitempty"`
	PublishedAt      time.Time    `json:"published_at,omitzero"`
	CreatedAt        time.Time    `json:"created_at,omitzero"`
	UpdatedAt        time.Time    `json:"updated_at,omitzero"`
	DeletedAt        *time.Time   `json:"deleted_at,omitempty"`
	PinnedAt         *time.Time   `json:"pinned_at,omitempty"`
	Status           int          `json:"status"`
	SaveFrom         *string      `json:"save_from,omitempty"`
	Public           AccessType   `json:"public"`
	LikesCount       int          `json:"likes_count"`
	CommentsCount    int          `json:"comments_count"`
	HasImage         bool         `json:"has_image"`
	HasAttachment    bool         `json:"has_attachment"`
	HasBookmark      bool         `json:"has_bookmark"`
	WordCount        int          `json:"word_count"`
	Tags             []string     `json:"tags,omitempty"`
	ShareExpiredTime *time.Time   `json:"share_expired_time,omitempty"`
}

type NoteContent struct {
	UpdatedAt      time.Time         `json:"updated_at,omitzero"`
	Abstract       string            `json:"abstract"`
	Format         string            `json:"format"`
	Source         string            `json:"source"`
	HTML           string            `json:"html"`
	DraftVersion   int               `json:"draft_version"`
	DocDynamicData []json.RawMessage `json:"doc_dynamic_data,omitempty"`
}

type ListNotesOptions struct {
	Status *int `url:"status,omitempty"`
	Page   *int `url:"page,omitempty"`
	Limit  *int `url:"limit,omitempty"`
}

// NotePage keeps pinned notes separate from the ordinary list.
type NotePage struct {
	Page[*Note]
	Pinned []*Note
}

type CreateNoteRequest struct {
	Body string `json:"body"`
}

type CreateNoteResponse struct {
	ID      int64  `json:"id"`
	Slug    string `json:"slug"`
	NoteURL string `json:"note_url"`
}

type UpdateNoteRequest struct {
	Source   string `json:"source"`
	HTML     string `json:"html"`
	Abstract string `json:"abstract"`
	Status   *int   `json:"status,omitempty"`
}

// List returns pinned and ordinary notes for the current user.
func (s *NoteService) List(ctx context.Context, request *ListNotesOptions, opts ...RequestOption) (*NotePage, *Response, error) {
	type result struct {
		Pinned  []*Note `json:"pin_notes"`
		Notes   []*Note `json:"notes"`
		HasMore *bool   `json:"has_more"`
	}
	data, resp, err := execute[result](ctx, s.client, http.MethodGet, "notes", request, opts)
	if err != nil {
		return nil, resp, err
	}
	page := pageOf(data.Notes, resp)
	page.HasMore = data.HasMore
	return &NotePage{Page: *page, Pinned: data.Pinned}, resp, nil
}

// Get fetches a short note by ID.
func (s *NoteService) Get(ctx context.Context, noteID int64, opts ...RequestOption) (*Note, *Response, error) {
	id, err := numericSegment(noteID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Note](ctx, s.client, http.MethodGet, "notes/"+id, nil, opts)
}

// Create creates a short note from Markdown.
func (s *NoteService) Create(ctx context.Context, request CreateNoteRequest, opts ...RequestOption) (*CreateNoteResponse, *Response, error) {
	return execute[*CreateNoteResponse](ctx, s.client, http.MethodPost, "notes", request, opts)
}

// Update updates a short note's source, HTML, abstract, and optional status.
func (s *NoteService) Update(ctx context.Context, noteID int64, request *UpdateNoteRequest, opts ...RequestOption) (*Note, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("note update request is required")
	}
	id, err := numericSegment(noteID)
	if err != nil {
		return nil, nil, err
	}
	type result struct {
		Note *Note `json:"data"`
	}
	data, resp, err := execute[result](ctx, s.client, http.MethodPut, "notes/"+id, request, opts)
	if err != nil {
		return nil, resp, err
	}
	if data.Note == nil {
		return nil, resp, fmt.Errorf("%w: missing updated note", ErrInvalidResponse)
	}
	return data.Note, resp, nil
}
