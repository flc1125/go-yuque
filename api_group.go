package yuque

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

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

// GroupListRequest filters a team membership list. The page size is 100.
type GroupListRequest struct {
	Role   *GroupRole `url:"role,omitempty"`
	Offset *int       `url:"offset,omitempty"`
}

// GetUserGroups lists the teams to which the given user belongs.
func (s *userService) GetUserGroups(ctx context.Context, user any, request *GroupListRequest, opts ...RequestOption) ([]*Group, *Response, error) {
	id, err := pathID(user)
	if err != nil {
		return nil, nil, err
	}
	return execute[oneOrMany[*Group]](ctx, s.client, http.MethodGet, "users/"+id+"/groups", request, opts)
}

// GetGroupMembers lists a team's members and their roles.
func (s *groupService) GetGroupMembers(ctx context.Context, group any, request *GroupListRequest, opts ...RequestOption) ([]*GroupMember, *Response, error) {
	id, err := pathID(group)
	if err != nil {
		return nil, nil, err
	}
	return execute[[]*GroupMember](ctx, s.client, http.MethodGet, "groups/"+id+"/users", request, opts)
}

type UpdateGroupMemberRequest struct {
	Role *GroupRole `json:"role,omitempty"`
}

type DeleteGroupMemberResponse struct {
	UserID json.Number `json:"user_id"`
}

// UpdateGroupMember changes the role of a team member.
func (s *groupService) UpdateGroupMember(ctx context.Context, group, user any, request *UpdateGroupMemberRequest, opts ...RequestOption) (*GroupMember, *Response, error) {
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

// DeleteGroupMember removes a user from a team.
func (s *groupService) DeleteGroupMember(ctx context.Context, group, user any, opts ...RequestOption) (*DeleteGroupMemberResponse, *Response, error) {
	path, err := groupMemberPath(group, user)
	if err != nil {
		return nil, nil, err
	}
	return execute[*DeleteGroupMemberResponse](ctx, s.client, http.MethodDelete, path, nil, opts)
}

func groupMemberPath(group, user any) (string, error) {
	groupID, err := pathID(group)
	if err != nil {
		return "", err
	}
	userID, err := pathID(user)
	if err != nil {
		return "", err
	}
	return "groups/" + groupID + "/users/" + userID, nil
}
