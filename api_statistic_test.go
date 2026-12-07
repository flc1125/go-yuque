package yuque

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatisticService_GetGroupStatistics(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/groups/group_name/statistics", r.URL.Path)

		_, _ = w.Write(loadData(t, "internal/testdata/api/statistic/get_group_statistics.json"))
	}))

	resp, _, err := client.StatisticService.GetGroupStatistics(ctx, "group_name")
	require.NoError(t, err)

	assert.Equal(t, &GetGroupStatisticsResponse{
		BizDate:                "20250301",
		UserID:                 1781111,
		OrganizationID:         35111,
		MemberCount:            26,
		CollaboratorCount:      58,
		DayReadCount:           0,
		DayWriteCount:          0,
		WriteCount:             75556,
		ReadCount:              20822,
		ReadCount30:            756,
		ReadCount365:           8917,
		CommentCount:           507,
		CommentCount30:         11,
		CommentCount365:        249,
		LikeCount:              84,
		LikeCount30:            11,
		LikeCount365:           39,
		FollowCount:            17,
		CollectCount:           27,
		DocCount:               1623,
		SheetCount:             151,
		BoardCount:             29,
		ShowCount:              0,
		ResourceCount:          0,
		ArtBoardCount:          0,
		AttachmentCount:        0,
		BookCount:              28,
		PublicBookCount:        1,
		PrivateBookCount:       27,
		BookBookCount:          25,
		BookResourceCount:      0,
		BookDesignCount:        0,
		BookThreadCount:        3,
		DataUsage:              0,
		GrainsCount:            0,
		GrainsCountSum:         0,
		GrainsCountConsume:     0,
		InteractionPeopleCount: 34,
		ContentCount:           1806,
		CollaborationCount:     97013,
		WorkingHours:           38870,
		Baike:                  1.7,
		TableCount:             3,
	}, resp)
}

func TestStatisticService_DetailedReports(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		query := r.URL.Query()
		switch r.URL.Path {
		case "/groups/42/statistics":
			fmt.Fprint(w, `{"data":{"bizdate":"20261207","member_count":"26","baike":"1.7"}}`) //nolint:errcheck
		case "/groups/42/statistics/members":
			assert.Equal(t, "30", query.Get("range"))
			assert.Equal(t, "2", query.Get("page"))
			assert.Equal(t, "10", query.Get("limit"))
			assert.Equal(t, "write_doc_count", query.Get("sortField"))
			assert.Equal(t, "asc", query.Get("sortOrder"))
			fmt.Fprint(w, `{"data":{"members":[{"user_id":"7","write_doc_count":8}],"total":24}}`) //nolint:errcheck
		case "/groups/team/statistics/books":
			assert.Equal(t, "Guide", query.Get("name"))
			fmt.Fprint(w, `{"data":{"books":{"book_id":49,"name":"Guide","like_rank_rate":"0.25"},"total":1}}`) //nolint:errcheck
		case "/groups/team/statistics/docs":
			assert.Equal(t, "49", query.Get("bookId"))
			assert.Equal(t, "0", query.Get("range"))
			assert.Equal(t, "created_at", query.Get("sortField"))
			fmt.Fprint(w, `{"data":{"docs":[{"doc_id":"84","read_count":9007199254740993}],"total":1}}`) //nolint:errcheck
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	service := client.StatisticService
	summary, _, err := service.GetGroupStatistics(ctx, int64(42))
	require.NoError(t, err)
	assert.Equal(t, "20261207", summary.BizDate)
	assert.Equal(t, 26, summary.MemberCount)
	assert.InDelta(t, 1.7, summary.Baike, 1e-9)

	members, _, err := service.GetGroupMemberStatistics(ctx, 42, &GetStatisticsRequest{
		Range: new(StatisticRange30Days), Page: new(2), Limit: new(10),
		SortField: "write_doc_count", SortOrder: StatisticSortAscending,
	})
	require.NoError(t, err)
	assert.Equal(t, 24, members.Total)
	require.Len(t, members.Members, 1)
	assert.Equal(t, "7", members.Members[0].UserID.String())
	assert.Equal(t, "8", members.Members[0].WriteDocCount.String())

	books, _, err := service.GetGroupBookStatistics(ctx, "team", &GetStatisticsRequest{Name: "Guide"})
	require.NoError(t, err)
	require.Len(t, books.Books, 1)
	assert.Equal(t, "49", books.Books[0].BookID.String())

	docs, _, err := service.GetGroupDocStatistics(ctx, "team", &GetDocStatisticsRequest{
		GetStatisticsRequest: GetStatisticsRequest{Range: new(StatisticRangeAll), SortField: "created_at"},
		BookID:               new(int64(49)),
	})
	require.NoError(t, err)
	require.Len(t, docs.Docs, 1)
	assert.Equal(t, "9007199254740993", docs.Docs[0].ReadCount.String())
}
