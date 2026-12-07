package yuque

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type noteService struct {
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

type GetNotesRequest struct {
	Status *int `url:"status,omitempty"`
	Page   *int `url:"page,omitempty"`
	Limit  *int `url:"limit,omitempty"`
}

type GetNotesResponse struct {
	PinNotes []*Note `json:"pin_notes"`
	Notes    []*Note `json:"notes"`
	HasMore  bool    `json:"has_more"`
}

type CreateNoteRequest struct {
	Body string `json:"body"`
}

type CreateNoteResponse struct {
	ID      int64  `json:"id"`
	Slug    string `json:"slug"`
	NoteURL string `json:"note_url"`
	// Success is the flag from the response envelope.
	Success bool `json:"-"`
}

type UpdateNoteRequest struct {
	Source   string `json:"source"`
	HTML     string `json:"html"`
	Abstract string `json:"abstract"`
	Status   *int   `json:"status,omitempty"`
}

// GetNotes returns pinned and ordinary notes for the current user.
func (s *noteService) GetNotes(ctx context.Context, request *GetNotesRequest, opts ...RequestOption) (*GetNotesResponse, *Response, error) {
	return execute[*GetNotesResponse](ctx, s.client, http.MethodGet, "notes", request, opts)
}

// GetNote fetches a short note by ID.
func (s *noteService) GetNote(ctx context.Context, noteID any, opts ...RequestOption) (*Note, *Response, error) {
	id, err := pathID(noteID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Note](ctx, s.client, http.MethodGet, "notes/"+id, nil, opts)
}

// CreateNote creates a short note from Markdown.
func (s *noteService) CreateNote(ctx context.Context, request *CreateNoteRequest, opts ...RequestOption) (*CreateNoteResponse, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("note creation request is required")
	}
	note, resp, err := execute[CreateNoteResponse](ctx, s.client, http.MethodPost, "notes", request, opts)
	if err != nil {
		return nil, resp, err
	}
	if resp.rawBody.Success != nil {
		note.Success = *resp.rawBody.Success
	}
	return &note, resp, nil
}

// UpdateNote updates a short note's source, HTML, abstract, and optional status.
func (s *noteService) UpdateNote(ctx context.Context, noteID any, request *UpdateNoteRequest, opts ...RequestOption) (*Note, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("note update request is required")
	}
	id, err := pathID(noteID)
	if err != nil {
		return nil, nil, err
	}
	type result struct {
		Note *Note `json:"data"`
	}
	data, resp, err := execute[result](ctx, s.client, http.MethodPut, "notes/"+id, request, opts)
	return data.Note, resp, err
}
