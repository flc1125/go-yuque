package yuque

import (
	"context"
	"net/http"
)

// StatisticsService retrieves team and resource statistics.
type StatisticsService interface {
	// Summary 团队.汇总统计数据
	Summary(ctx context.Context, group AccountRef, opts ...RequestOption) (*GroupStatistics, *Response, error)

	// ListMembers returns a page of team member statistics.
	// SortField accepts write_doc_count, write_count, read_count, and like_count.
	ListMembers(ctx context.Context, group AccountRef, options *ListStatisticsOptions, opts ...RequestOption) (*Page[*MemberStatistics], *Response, error)

	// ListRepos returns a page of team repository statistics.
	// SortField accepts content_updated_at_ms, word_count, post_count, read_count,
	// like_count, watch_count, and comment_count.
	ListRepos(ctx context.Context, group AccountRef, options *ListStatisticsOptions, opts ...RequestOption) (*Page[*RepositoryStatistics], *Response, error)

	// ListDocs returns a page of team document statistics.
	// SortField accepts content_updated_at, word_count, read_count, like_count,
	// comment_count, and created_at.
	ListDocs(ctx context.Context, group AccountRef, options *ListDocStatisticsOptions, opts ...RequestOption) (*Page[*DocStatistics], *Response, error)
}

type statisticsService struct {
	client *Client
}

func (s *statisticsService) Summary(ctx context.Context, group AccountRef, opts ...RequestOption) (*GroupStatistics, *Response, error) {
	return getGroupStatistic[*GroupStatistics](ctx, s.client, group, "", nil, opts)
}

type GroupStatistics struct {
	BizDate                string  `json:"bizdate,omitempty"`
	UserID                 int64   `json:"user_id,omitempty"`
	OrganizationID         int64   `json:"organization_id,omitempty"`
	MemberCount            int64   `json:"member_count,omitempty"`             // 成员数
	CollaboratorCount      int64   `json:"collaborator_count,omitempty"`       // 协作者数
	DayReadCount           int64   `json:"day_read_count,omitempty"`           // 当日阅读量
	DayWriteCount          int64   `json:"day_write_count,omitempty"`          // 当日编辑次数
	WriteCount             int64   `json:"write_count,omitempty"`              // 编辑次数
	ReadCount              int64   `json:"read_count,omitempty"`               // 阅读量
	ReadCount30            int64   `json:"read_count_30,omitempty"`            // 阅读量 (30天)
	ReadCount365           int64   `json:"read_count_365,omitempty"`           // 阅读量 (一年)
	CommentCount           int64   `json:"comment_count,omitempty"`            // 评论量
	CommentCount30         int64   `json:"comment_count_30,omitempty"`         // 评论量 (30天)
	CommentCount365        int64   `json:"comment_count_365,omitempty"`        // 评论量 (一年)
	LikeCount              int64   `json:"like_count,omitempty"`               // 点赞量
	LikeCount30            int64   `json:"like_count_30,omitempty"`            // 点赞量 (30天)
	LikeCount365           int64   `json:"like_count_365,omitempty"`           // 点赞量 (一年)
	FollowCount            int64   `json:"follow_count,omitempty"`             // 关注量
	CollectCount           int64   `json:"collect_count,omitempty"`            // 收藏量
	DocCount               int64   `json:"doc_count,omitempty"`                // 文档数量
	SheetCount             int64   `json:"sheet_count,omitempty"`              // 表格数量
	BoardCount             int64   `json:"board_count,omitempty"`              // 画板数量
	ShowCount              int64   `json:"show_count,omitempty"`               // 演示文稿数量
	ResourceCount          int64   `json:"resource_count,omitempty"`           // 资源数量
	ArtBoardCount          int64   `json:"artboard_count,omitempty"`           // 图集数量
	AttachmentCount        int64   `json:"attachment_count,omitempty"`         // 附件数量
	BookCount              int64   `json:"book_count,omitempty"`               // 知识库总数量
	PublicBookCount        int64   `json:"public_book_count,omitempty"`        // 公开知识库数量
	PrivateBookCount       int64   `json:"private_book_count,omitempty"`       // 私密知识库数量
	BookBookCount          int64   `json:"book_book_count,omitempty"`          // 文档知识库数量
	BookResourceCount      int64   `json:"book_resource_count,omitempty"`      // 资源知识库数量
	BookDesignCount        int64   `json:"book_design_count,omitempty"`        // 图片知识库数量
	BookThreadCount        int64   `json:"book_thread_count,omitempty"`        // 话题知识库数量
	DataUsage              int64   `json:"data_usage,omitempty"`               // 流量使用量
	GrainsCount            int64   `json:"grains_count,omitempty"`             // 当前稻谷数
	GrainsCountSum         int64   `json:"grains_count_sum,omitempty"`         // 累计获得稻谷数
	GrainsCountConsume     int64   `json:"grains_count_consume,omitempty"`     // 已消耗稻谷数
	InteractionPeopleCount int64   `json:"interaction_people_count,omitempty"` // 知识交流人数
	ContentCount           int64   `json:"content_count,omitempty"`            // 知识财富数
	CollaborationCount     int64   `json:"collaboration_count,omitempty"`      // 知识协同次数
	WorkingHours           int64   `json:"working_hours,omitempty"`            // 协同提效时长 (小时)
	Baike                  float64 `json:"baike,omitempty"`                    // 百科全书卷数
	TableCount             int64   `json:"table_count,omitempty"`
}

// UnmarshalJSON decodes number and decimal-string variants of Yuque statistics.
func (s *GroupStatistics) UnmarshalJSON(data []byte) error {
	type summary GroupStatistics
	return decodeNumericFields(data, (*summary)(s))
}

type StatisticRange int

const (
	StatisticRangeAll     StatisticRange = 0
	StatisticRange30Days  StatisticRange = 30
	StatisticRange365Days StatisticRange = 365
)

type StatisticSortOrder string

const (
	StatisticSortAscending  StatisticSortOrder = "asc"
	StatisticSortDescending StatisticSortOrder = "desc"
)

// ListStatisticsOptions filters and sorts a paginated team-statistics report.
type ListStatisticsOptions struct {
	Name      string             `url:"name,omitempty"`
	Range     *StatisticRange    `url:"range,omitempty"`
	Page      *int               `url:"page,omitempty"`
	Limit     *int               `url:"limit,omitempty"`
	SortField string             `url:"sortField,omitempty"`
	SortOrder StatisticSortOrder `url:"sortOrder,omitempty"`
}

// ListDocStatisticsOptions can restrict the report to a single knowledge repository.
type ListDocStatisticsOptions struct {
	ListStatisticsOptions
	RepoID *int64 `url:"bookId,omitempty"`
}

func (s *statisticsService) ListMembers(ctx context.Context, group AccountRef, options *ListStatisticsOptions, opts ...RequestOption) (*Page[*MemberStatistics], *Response, error) {
	type result struct {
		Members oneOrMany[*MemberStatistics] `json:"members"`
		Total   *int                         `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/members", options, opts)
	if err != nil {
		return nil, resp, err
	}
	return statisticPage([]*MemberStatistics(data.Members), data.Total, resp), resp, nil
}

func (s *statisticsService) ListRepos(ctx context.Context, group AccountRef, options *ListStatisticsOptions, opts ...RequestOption) (*Page[*RepositoryStatistics], *Response, error) {
	type result struct {
		Books oneOrMany[*RepositoryStatistics] `json:"books"`
		Total *int                             `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/books", options, opts)
	if err != nil {
		return nil, resp, err
	}
	return statisticPage([]*RepositoryStatistics(data.Books), data.Total, resp), resp, nil
}

func (s *statisticsService) ListDocs(ctx context.Context, group AccountRef, options *ListDocStatisticsOptions, opts ...RequestOption) (*Page[*DocStatistics], *Response, error) {
	type result struct {
		Docs  oneOrMany[*DocStatistics] `json:"docs"`
		Total *int                      `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/docs", options, opts)
	if err != nil {
		return nil, resp, err
	}
	return statisticPage([]*DocStatistics(data.Docs), data.Total, resp), resp, nil
}

func statisticPage[T any](items []T, total *int, resp *Response) *Page[T] {
	page := pageOf(items, resp)
	if total != nil {
		page.Total = total
	}
	return page
}

func getGroupStatistic[T any](ctx context.Context, client *Client, group AccountRef, suffix string, request any, opts []RequestOption) (T, *Response, error) {
	id, err := group.segment()
	if err != nil {
		var zero T
		return zero, nil, err
	}
	return execute[T](ctx, client, http.MethodGet, "groups/"+id+"/statistics"+suffix, request, opts)
}
