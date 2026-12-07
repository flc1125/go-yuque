package yuque

import (
	"context"
	"encoding/json"
	"net/http"
)

type statisticService struct {
	client *Client
}

// GetGroupStatistics 团队.汇总统计数据
func (s *statisticService) GetGroupStatistics(ctx context.Context, login any, opts ...RequestOption) (*GetGroupStatisticsResponse, *Response, error) {
	return getGroupStatistic[*GetGroupStatisticsResponse](ctx, s.client, login, "", nil, opts)
}

type GetGroupStatisticsResponse struct {
	BizDate                string  `json:"bizdate,omitempty"`
	UserID                 int     `json:"user_id,omitempty"`
	OrganizationID         int     `json:"organization_id,omitempty"`
	MemberCount            int     `json:"member_count,omitempty"`             // 成员数
	CollaboratorCount      int     `json:"collaborator_count,omitempty"`       // 协作者数
	DayReadCount           int     `json:"day_read_count,omitempty"`           // 当日阅读量
	DayWriteCount          int     `json:"day_write_count,omitempty"`          // 当日编辑次数
	WriteCount             int     `json:"write_count,omitempty"`              // 编辑次数
	ReadCount              int     `json:"read_count,omitempty"`               // 阅读量
	ReadCount30            int     `json:"read_count_30,omitempty"`            // 阅读量 (30天)
	ReadCount365           int     `json:"read_count_365,omitempty"`           // 阅读量 (一年)
	CommentCount           int     `json:"comment_count,omitempty"`            // 评论量
	CommentCount30         int     `json:"comment_count_30,omitempty"`         // 评论量 (30天)
	CommentCount365        int     `json:"comment_count_365,omitempty"`        // 评论量 (一年)
	LikeCount              int     `json:"like_count,omitempty"`               // 点赞量
	LikeCount30            int     `json:"like_count_30,omitempty"`            // 点赞量 (30天)
	LikeCount365           int     `json:"like_count_365,omitempty"`           // 点赞量 (一年)
	FollowCount            int     `json:"follow_count,omitempty"`             // 关注量
	CollectCount           int     `json:"collect_count,omitempty"`            // 收藏量
	DocCount               int     `json:"doc_count,omitempty"`                // 文档数量
	SheetCount             int     `json:"sheet_count,omitempty"`              // 表格数量
	BoardCount             int     `json:"board_count,omitempty"`              // 画板数量
	ShowCount              int     `json:"show_count,omitempty"`               // 演示文稿数量
	ResourceCount          int     `json:"resource_count,omitempty"`           // 资源数量
	ArtBoardCount          int     `json:"artboard_count,omitempty"`           // 图集数量
	AttachmentCount        int     `json:"attachment_count,omitempty"`         // 附件数量
	BookCount              int     `json:"book_count,omitempty"`               // 知识库总数量
	PublicBookCount        int     `json:"public_book_count,omitempty"`        // 公开知识库数量
	PrivateBookCount       int     `json:"private_book_count,omitempty"`       // 私密知识库数量
	BookBookCount          int     `json:"book_book_count,omitempty"`          // 文档知识库数量
	BookResourceCount      int     `json:"book_resource_count,omitempty"`      // 资源知识库数量
	BookDesignCount        int     `json:"book_design_count,omitempty"`        // 图片知识库数量
	BookThreadCount        int     `json:"book_thread_count,omitempty"`        // 话题知识库数量
	DataUsage              int     `json:"data_usage,omitempty"`               // 流量使用量
	GrainsCount            int     `json:"grains_count,omitempty"`             // 当前稻谷数
	GrainsCountSum         int     `json:"grains_count_sum,omitempty"`         // 累计获得稻谷数
	GrainsCountConsume     int     `json:"grains_count_consume,omitempty"`     // 已消耗稻谷数
	InteractionPeopleCount int     `json:"interaction_people_count,omitempty"` // 知识交流人数
	ContentCount           int     `json:"content_count,omitempty"`            // 知识财富数
	CollaborationCount     int     `json:"collaboration_count,omitempty"`      // 知识协同次数
	WorkingHours           int     `json:"working_hours,omitempty"`            // 协同提效时长 (小时)
	Baike                  float64 `json:"baike,omitempty"`                    // 百科全书卷数
	TableCount             int     `json:"table_count,omitempty"`
}

// UnmarshalJSON accepts quoted statistics while preserving the public numeric fields.
func (s *GetGroupStatisticsResponse) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for key, raw := range fields {
		// All fields except the business date are numeric.
		if key == "bizdate" || len(raw) == 0 || raw[0] != '"' {
			continue
		}
		var number json.Number
		if err := json.Unmarshal(raw, &number); err == nil && number != "" {
			fields[key] = json.RawMessage(number)
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	type groupStatistics GetGroupStatisticsResponse
	return json.Unmarshal(normalized, (*groupStatistics)(s))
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

// GetStatisticsRequest filters and sorts a paginated team-statistics report.
type GetStatisticsRequest struct {
	Name      string             `url:"name,omitempty"`
	Range     *StatisticRange    `url:"range,omitempty"`
	Page      *int               `url:"page,omitempty"`
	Limit     *int               `url:"limit,omitempty"`
	SortField string             `url:"sortField,omitempty"`
	SortOrder StatisticSortOrder `url:"sortOrder,omitempty"`
}

// GetDocStatisticsRequest can restrict the report to a single knowledge repository.
type GetDocStatisticsRequest struct {
	GetStatisticsRequest
	BookID *int64 `url:"bookId,omitempty"`
}

type GetGroupMemberStatisticsResponse struct {
	Members []*MemberStatistics
	Total   int
}

type GetGroupBookStatisticsResponse struct {
	Books []*BookStatistics
	Total int
}

type GetGroupDocStatisticsResponse struct {
	Docs  []*DocStatistics
	Total int
}

// GetGroupMemberStatistics returns a team's paginated member statistics.
// SortField accepts write_doc_count, write_count, read_count, and like_count.
func (s *statisticService) GetGroupMemberStatistics(ctx context.Context, group any, request *GetStatisticsRequest, opts ...RequestOption) (*GetGroupMemberStatisticsResponse, *Response, error) {
	type result struct {
		Members oneOrMany[*MemberStatistics] `json:"members"`
		Total   int                          `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/members", request, opts)
	if err != nil {
		return nil, resp, err
	}
	return &GetGroupMemberStatisticsResponse{Members: data.Members, Total: data.Total}, resp, nil
}

// GetGroupBookStatistics returns a team's paginated knowledge repository statistics.
// SortField accepts content_updated_at_ms, word_count, post_count, read_count, like_count,
// watch_count, and comment_count.
func (s *statisticService) GetGroupBookStatistics(ctx context.Context, group any, request *GetStatisticsRequest, opts ...RequestOption) (*GetGroupBookStatisticsResponse, *Response, error) {
	type result struct {
		Books oneOrMany[*BookStatistics] `json:"books"`
		Total int                        `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/books", request, opts)
	if err != nil {
		return nil, resp, err
	}
	return &GetGroupBookStatisticsResponse{Books: data.Books, Total: data.Total}, resp, nil
}

// GetGroupDocStatistics returns a team's paginated document statistics.
// SortField accepts content_updated_at, word_count, read_count, like_count,
// comment_count, and created_at.
func (s *statisticService) GetGroupDocStatistics(ctx context.Context, group any, request *GetDocStatisticsRequest, opts ...RequestOption) (*GetGroupDocStatisticsResponse, *Response, error) {
	type result struct {
		Docs  oneOrMany[*DocStatistics] `json:"docs"`
		Total int                       `json:"total"`
	}
	data, resp, err := getGroupStatistic[result](ctx, s.client, group, "/docs", request, opts)
	if err != nil {
		return nil, resp, err
	}
	return &GetGroupDocStatisticsResponse{Docs: data.Docs, Total: data.Total}, resp, nil
}

func getGroupStatistic[T any](ctx context.Context, client *Client, group any, suffix string, request any, opts []RequestOption) (T, *Response, error) {
	id, err := pathID(group)
	if err != nil {
		var zero T
		return zero, nil, err
	}
	return execute[T](ctx, client, http.MethodGet, "groups/"+id+"/statistics"+suffix, request, opts)
}
