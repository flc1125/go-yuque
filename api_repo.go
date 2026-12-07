package yuque

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type RepoService struct {
	client *Client
}

type Repository struct {
	ID               int64          `json:"id"`
	Type             RepositoryType `json:"type"`
	Slug             string         `json:"slug"`
	Name             string         `json:"name"`
	UserID           int64          `json:"user_id"`
	Description      string         `json:"description"`
	TocYML           string         `json:"toc_yml"`
	CreatorID        int64          `json:"creator_id"`
	Public           AccessType     `json:"public"`
	ItemsCount       int            `json:"items_count"`
	LikesCount       int            `json:"likes_count"`
	WatchesCount     int            `json:"watches_count"`
	ContentUpdatedAt time.Time      `json:"content_updated_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	Namespace        string         `json:"namespace"`
	User             *User          `json:"user"`
}

// ListReposOptions filters and paginates a user's or team's repositories.
type ListReposOptions struct {
	Offset          *int           `url:"offset,omitempty"`
	Limit           *int           `url:"limit,omitempty"`
	Type            RepositoryType `url:"type,omitempty"`
	FilterByAbility string         `url:"filterByAbility,omitempty"`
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

// ListForUser lists repositories owned by a user identified by login or ID.
func (s *RepoService) ListForUser(ctx context.Context, user AccountRef, request *ListReposOptions, opts ...RequestOption) (*Page[*Repository], *Response, error) {
	return s.getOwnerRepos(ctx, "users", user, request, opts)
}

// ListForGroup lists repositories owned by a team identified by login or ID.
func (s *RepoService) ListForGroup(ctx context.Context, group AccountRef, request *ListReposOptions, opts ...RequestOption) (*Page[*Repository], *Response, error) {
	return s.getOwnerRepos(ctx, "groups", group, request, opts)
}

func (s *RepoService) getOwnerRepos(ctx context.Context, ownerType string, owner AccountRef, request *ListReposOptions, opts []RequestOption) (*Page[*Repository], *Response, error) {
	path, err := ownerReposPath(ownerType, owner)
	if err != nil {
		return nil, nil, err
	}
	return listPage[*Repository](ctx, s.client, path, request, opts)
}

// CreateForUser creates a repository owned by the given user.
func (s *RepoService) CreateForUser(ctx context.Context, user AccountRef, request CreateRepoRequest, opts ...RequestOption) (*Repository, *Response, error) {
	return s.createOwnerRepo(ctx, "users", user, request, opts)
}

// CreateForGroup creates a repository owned by the given team.
func (s *RepoService) CreateForGroup(ctx context.Context, group AccountRef, request CreateRepoRequest, opts ...RequestOption) (*Repository, *Response, error) {
	return s.createOwnerRepo(ctx, "groups", group, request, opts)
}

func (s *RepoService) createOwnerRepo(ctx context.Context, ownerType string, owner AccountRef, request CreateRepoRequest, opts []RequestOption) (*Repository, *Response, error) {
	if request.Name == "" || request.Slug == "" {
		return nil, nil, errors.New("repository name and slug are required")
	}
	path, err := ownerReposPath(ownerType, owner)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Repository](ctx, s.client, http.MethodPost, path, request, opts)
}

// Get fetches repository details by ID or owner/slug namespace.
func (s *RepoService) Get(ctx context.Context, repository RepoRef, opts ...RequestOption) (*Repository, *Response, error) {
	path, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return execute[*Repository](ctx, s.client, http.MethodGet, path, nil, opts)
}

// Update updates repository metadata or replaces its table of contents.
func (s *RepoService) Update(ctx context.Context, repository RepoRef, request *UpdateRepoRequest, opts ...RequestOption) (*Repository, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("repository update request is required")
	}
	path, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return execute[*Repository](ctx, s.client, http.MethodPut, path, request, opts)
}

// Delete deletes the repository identified by ID or owner/slug namespace.
func (s *RepoService) Delete(ctx context.Context, repository RepoRef, opts ...RequestOption) (*Repository, *Response, error) {
	path, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return execute[*Repository](ctx, s.client, http.MethodDelete, path, nil, opts)
}

func ownerReposPath(ownerType string, owner AccountRef) (string, error) {
	id, err := owner.segment()
	if err != nil {
		return "", err
	}
	return ownerType + "/" + id + "/repos", nil
}
