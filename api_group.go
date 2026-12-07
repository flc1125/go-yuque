package yuque

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// GroupService manages team memberships.
type GroupService interface {
	// ListMembers lists a team's members and their roles.
	ListMembers(ctx context.Context, group AccountRef, request *ListMembershipOptions, opts ...RequestOption) (*Page[*GroupMember], *Response, error)

	// UpdateMember changes the role of a team member.
	UpdateMember(ctx context.Context, group, user AccountRef, request *UpdateGroupMemberRequest, opts ...RequestOption) (*GroupMember, *Response, error)

	// DeleteMember removes a user from a team.
	DeleteMember(ctx context.Context, group, user AccountRef, opts ...RequestOption) (*DeleteGroupMemberResponse, *Response, error)
}

type groupService struct {
	client *Client
}

type GroupRole int

const (
	GroupRoleAdmin    GroupRole = 0
	GroupRoleMember   GroupRole = 1
	GroupRoleReadOnly GroupRole = 2
)

// Group is a Yuque team.
type Group struct {
	ID               int64     `json:"id"`
	Type             string    `json:"type"`
	Login            string    `json:"login"`
	Name             string    `json:"name"`
	AvatarURL        string    `json:"avatar_url"`
	BooksCount       int       `json:"books_count"`
	PublicBooksCount int       `json:"public_books_count"`
	MembersCount     int       `json:"members_count"`
	Public           int       `json:"public"`
	Description      string    `json:"description"`
	CreatedAt        time.Time `json:"created_at,omitzero"`
	UpdatedAt        time.Time `json:"updated_at,omitzero"`
}

// GroupMember associates a user with a team's role.
type GroupMember struct {
	ID        int64     `json:"id"`
	GroupID   int64     `json:"group_id"`
	UserID    int64     `json:"user_id"`
	Role      GroupRole `json:"role"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
	Group     *Group    `json:"group,omitempty"`
	User      *User     `json:"user,omitempty"`
}

// ListMembershipOptions filters a team membership list. The page size is 100.
type ListMembershipOptions struct {
	Role   *GroupRole `url:"role,omitempty"`
	Offset *int       `url:"offset,omitempty"`
}

func (s *userService) ListGroups(ctx context.Context, user AccountRef, request *ListMembershipOptions, opts ...RequestOption) (*Page[*Group], *Response, error) {
	id, err := user.segment()
	if err != nil {
		return nil, nil, err
	}
	items, resp, err := execute[oneOrMany[*Group]](ctx, s.client, http.MethodGet, "users/"+id+"/groups", request, opts)
	if err != nil {
		return nil, resp, err
	}
	return pageOf([]*Group(items), resp), resp, nil
}

func (s *groupService) ListMembers(ctx context.Context, group AccountRef, request *ListMembershipOptions, opts ...RequestOption) (*Page[*GroupMember], *Response, error) {
	id, err := group.segment()
	if err != nil {
		return nil, nil, err
	}
	return listPage[*GroupMember](ctx, s.client, "groups/"+id+"/users", request, opts)
}

type UpdateGroupMemberRequest struct {
	Role *GroupRole `json:"role,omitempty"`
}

type DeleteGroupMemberResponse struct {
	UserID int64 `json:"user_id"`
}

func (r *DeleteGroupMemberResponse) UnmarshalJSON(data []byte) error {
	type response DeleteGroupMemberResponse
	return decodeNumericFields(data, (*response)(r))
}

func (s *groupService) UpdateMember(ctx context.Context, group, user AccountRef, request *UpdateGroupMemberRequest, opts ...RequestOption) (*GroupMember, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("group member update request is required")
	}
	if request.Role != nil && (*request.Role < GroupRoleAdmin || *request.Role > GroupRoleReadOnly) {
		return nil, nil, fmt.Errorf("invalid group role %d", *request.Role)
	}
	path, err := groupMemberPath(group, user)
	if err != nil {
		return nil, nil, err
	}
	return execute[*GroupMember](ctx, s.client, http.MethodPut, path, request, opts)
}

func (s *groupService) DeleteMember(ctx context.Context, group, user AccountRef, opts ...RequestOption) (*DeleteGroupMemberResponse, *Response, error) {
	path, err := groupMemberPath(group, user)
	if err != nil {
		return nil, nil, err
	}
	return execute[*DeleteGroupMemberResponse](ctx, s.client, http.MethodDelete, path, nil, opts)
}

func groupMemberPath(group, user AccountRef) (string, error) {
	groupID, err := group.segment()
	if err != nil {
		return "", err
	}
	userID, err := user.segment()
	if err != nil {
		return "", err
	}
	return "groups/" + groupID + "/users/" + userID, nil
}
