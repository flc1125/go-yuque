package yuque

import (
	"context"
	"net/http"
	"time"
)

// UserService handles token checks and user lookups.
type UserService interface {
	// Ping 心跳
	Ping(ctx context.Context, opts ...RequestOption) (*HelloResponse, *Response, error)

	// Me 获取当前 Token 的用户详情
	Me(ctx context.Context, opts ...RequestOption) (*User, *Response, error)

	// ListGroups lists the teams to which the given user belongs.
	ListGroups(ctx context.Context, user AccountRef, request *ListMembershipOptions, opts ...RequestOption) (*Page[*Group], *Response, error)
}

type userService struct {
	client *Client
}

func (s *userService) Ping(ctx context.Context, opts ...RequestOption) (*HelloResponse, *Response, error) {
	return execute[*HelloResponse](ctx, s.client, http.MethodGet, "hello", nil, opts)
}

type HelloResponse struct {
	Message string `json:"message,omitempty"`
}

func (s *userService) Me(ctx context.Context, opts ...RequestOption) (*User, *Response, error) {
	return execute[*User](ctx, s.client, http.MethodGet, "user", nil, opts)
}

type User struct {
	ID               int64     `json:"id,omitempty"`
	Type             string    `json:"type,omitempty"`
	Login            string    `json:"login,omitempty"`
	Name             string    `json:"name,omitempty"`
	AvatarURL        string    `json:"avatar_url,omitempty"`
	BooksCount       int       `json:"books_count,omitempty"`
	PublicBooksCount int       `json:"public_books_count,omitempty"`
	FollowersCount   int       `json:"followers_count,omitempty"`
	FollowingCount   int       `json:"following_count,omitempty"`
	Public           int       `json:"public,omitempty"`
	Description      string    `json:"description,omitempty"`
	CreatedAt        time.Time `json:"created_at,omitzero"`
	UpdatedAt        time.Time `json:"updated_at,omitzero"`
	WorkID           string    `json:"work_id,omitempty"`
}
