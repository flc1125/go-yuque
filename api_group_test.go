package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroupService_MembershipRoutes(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /users/52/groups":
			assert.Equal(t, "0", r.URL.Query().Get("role"))
			assert.Equal(t, "100", r.URL.Query().Get("offset"))
			fmt.Fprint(w, `{"data":{"id":21,"login":"team","members_count":7}}`) //nolint:errcheck
		case "GET /groups/team/users":
			assert.Equal(t, "2", r.URL.Query().Get("role"))
			fmt.Fprint(w, `{"data":[{"group_id":21,"user_id":52,"role":2}]}`) //nolint:errcheck
		case "PUT /groups/team/users/52":
			var body json.RawMessage
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.JSONEq(t, `{"role":0}`, string(body))
			fmt.Fprint(w, `{"data":{"user_id":52,"role":0,"user":{"id":52}}}`) //nolint:errcheck
		case "DELETE /groups/21/users/writer":
			fmt.Fprint(w, `{"data":{"user_id":"52"}}`) //nolint:errcheck
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	groups, _, err := client.Users.ListGroups(ctx, AccountByID(52),
		&ListMembershipOptions{Role: new(GroupRoleAdmin), Offset: new(100)})
	require.NoError(t, err)
	require.Len(t, groups.Items, 1)
	assert.Equal(t, 7, groups.Items[0].MembersCount)

	members, _, err := client.Groups.ListMembers(ctx, AccountByLogin(groups.Items[0].Login),
		&ListMembershipOptions{Role: new(GroupRoleReadOnly)})
	require.NoError(t, err)
	require.Len(t, members.Items, 1)
	assert.Equal(t, GroupRoleReadOnly, members.Items[0].Role)

	updated, _, err := client.Groups.UpdateMember(ctx, AccountByLogin("team"), AccountByID(members.Items[0].UserID),
		&UpdateGroupMemberRequest{Role: new(GroupRoleAdmin)})
	require.NoError(t, err)
	assert.Equal(t, GroupRoleAdmin, updated.Role)
	require.NotNil(t, updated.User)
	assert.Equal(t, int64(52), updated.User.ID)

	deleted, _, err := client.Groups.DeleteMember(ctx, AccountByID(groups.Items[0].ID), AccountByLogin("writer"))
	require.NoError(t, err)
	assert.Equal(t, int64(52), deleted.UserID)
}
