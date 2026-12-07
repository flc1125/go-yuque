package yuque_test

import (
	"context"
	"testing"

	yuque "github.com/flc1125/go-yuque"
	"github.com/stretchr/testify/require"
)

type groupServiceStub struct {
	yuque.GroupService
}

func (groupServiceStub) ListMembers(context.Context, yuque.AccountRef, *yuque.ListMembershipOptions, ...yuque.RequestOption) (*yuque.Page[*yuque.GroupMember], *yuque.Response, error) {
	return &yuque.Page[*yuque.GroupMember]{Items: []*yuque.GroupMember{{UserID: 42}}}, nil, nil
}

func TestClientAcceptsCustomGroupService(t *testing.T) {
	client, err := yuque.NewClient("test-token")
	require.NoError(t, err)
	client.Groups = groupServiceStub{GroupService: client.Groups}

	page, _, err := client.Groups.ListMembers(t.Context(), yuque.AccountByID(7), nil)
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	require.Equal(t, int64(42), page.Items[0].UserID)
}
