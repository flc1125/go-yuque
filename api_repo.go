package yuque

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type repoService struct {
	client *Client
}

type Book struct {
	ID               int        `json:"id"`
	Type             BookType   `json:"type"`
	Slug             string     `json:"slug"`
	Name             string     `json:"name"`
	UserID           int        `json:"user_id"`
	Description      string     `json:"description"`
	TocYML           string     `json:"toc_yml"`
	CreatorID        int        `json:"creator_id"`
	Public           AccessType `json:"public"`
	ItemsCount       int        `json:"items_count"`
	LikesCount       int        `json:"likes_count"`
	WatchesCount     int        `json:"watches_count"`
	ContentUpdatedAt time.Time  `json:"content_updated_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	Namespace        string     `json:"namespace"`
	User             *User      `json:"user"`
}

// GetReposRequest filters and paginates a user's or team's repositories.
type GetReposRequest struct {
	Offset          *int     `url:"offset,omitempty"`
	Limit           *int     `url:"limit,omitempty"`
	Type            BookType `url:"type,omitempty"`
	FilterByAbility string   `url:"filterByAbility,omitempty"`
}

// CreateRepoRequest describes a new knowledge repository.
type CreateRepoRequest struct {
	Name            string      `json:"name"`
	Slug            string      `json:"slug"`
	Description     *string     `json:"description,omitempty"`
	Public          *AccessType `json:"public,omitempty"`
	EnhancedPrivacy *bool       `json:"enhancedPrivacy,omitempty"`
}

// UpdateRepoRequest describes changes to a knowledge repository.
type UpdateRepoRequest struct {
	Name        *string     `json:"name,omitempty"`
	Slug        *string     `json:"slug,omitempty"`
	Description *string     `json:"description,omitempty"`
	Public      *AccessType `json:"public,omitempty"`
	// TOC replaces the entire table of contents with the supplied Markdown.
	TOC *string `json:"toc,omitempty"`
}

// GetUserRepos lists repositories owned by a user identified by login or ID.
func (s *repoService) GetUserRepos(ctx context.Context, user any, request *GetReposRequest, opts ...RequestOption) ([]*Book, *Response, error) {
	return s.getOwnerRepos(ctx, "users", user, request, opts)
}

// GetGroupRepos lists repositories owned by a team identified by login or ID.
func (s *repoService) GetGroupRepos(ctx context.Context, group any, request *GetReposRequest, opts ...RequestOption) ([]*Book, *Response, error) {
	return s.getOwnerRepos(ctx, "groups", group, request, opts)
}

func (s *repoService) getOwnerRepos(ctx context.Context, ownerType string, owner any, request *GetReposRequest, opts []RequestOption) ([]*Book, *Response, error) {
	path, err := ownerReposPath(ownerType, owner)
	if err != nil {
		return nil, nil, err
	}
	return execute[[]*Book](ctx, s.client, http.MethodGet, path, request, opts)
}

// CreateUserRepo creates a repository owned by the given user.
func (s *repoService) CreateUserRepo(ctx context.Context, user any, request *CreateRepoRequest, opts ...RequestOption) (*Book, *Response, error) {
	return s.createOwnerRepo(ctx, "users", user, request, opts)
}

// CreateGroupRepo creates a repository owned by the given team.
func (s *repoService) CreateGroupRepo(ctx context.Context, group any, request *CreateRepoRequest, opts ...RequestOption) (*Book, *Response, error) {
	return s.createOwnerRepo(ctx, "groups", group, request, opts)
}

func (s *repoService) createOwnerRepo(ctx context.Context, ownerType string, owner any, request *CreateRepoRequest, opts []RequestOption) (*Book, *Response, error) {
	if request == nil || request.Name == "" || request.Slug == "" {
		return nil, nil, errors.New("repository name and slug are required")
	}
	path, err := ownerReposPath(ownerType, owner)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Book](ctx, s.client, http.MethodPost, path, request, opts)
}

// GetRepo fetches repository details by ID or owner/slug namespace.
func (s *repoService) GetRepo(ctx context.Context, bookID any, opts ...RequestOption) (*Book, *Response, error) {
	path, err := repoPath(bookID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Book](ctx, s.client, http.MethodGet, path, nil, opts)
}

// UpdateRepo updates repository metadata or replaces its table of contents.
func (s *repoService) UpdateRepo(ctx context.Context, bookID any, request *UpdateRepoRequest, opts ...RequestOption) (*Book, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("repository update request is required")
	}
	path, err := repoPath(bookID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Book](ctx, s.client, http.MethodPut, path, request, opts)
}

// DeleteRepo deletes the repository identified by ID or owner/slug namespace.
func (s *repoService) DeleteRepo(ctx context.Context, bookID any, opts ...RequestOption) (*Book, *Response, error) {
	path, err := repoPath(bookID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Book](ctx, s.client, http.MethodDelete, path, nil, opts)
}

func ownerReposPath(ownerType string, owner any) (string, error) {
	id, err := pathID(owner)
	if err != nil {
		return "", err
	}
	return ownerType + "/" + id + "/repos", nil
}
