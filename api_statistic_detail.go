package yuque

import "encoding/json"

// MemberStatistics is a row in a team member report. The SDK decodes numeric fields from numbers or decimal strings.
type MemberStatistics struct {
	BizDate          string          `json:"bizdate,omitempty"`
	UserID           int64           `json:"user_id,omitempty"`
	GroupID          int64           `json:"group_id,omitempty"`
	OrganizationID   int64           `json:"organization_id,omitempty"`
	WriteCount       int64           `json:"write_count,omitempty"`
	WriteCount30     int64           `json:"write_count_30,omitempty"`
	WriteCount365    int64           `json:"write_count_365,omitempty"`
	WriteDocCount    int64           `json:"write_doc_count,omitempty"`
	WriteDocCount30  int64           `json:"write_doc_count_30,omitempty"`
	WriteDocCount365 int64           `json:"write_doc_count_365,omitempty"`
	ReadCount        int64           `json:"read_count,omitempty"`
	ReadCount30      int64           `json:"read_count_30,omitempty"`
	ReadCount365     int64           `json:"read_count_365,omitempty"`
	LikeCount        int64           `json:"like_count,omitempty"`
	LikeCount30      int64           `json:"like_count_30,omitempty"`
	LikeCount365     int64           `json:"like_count_365,omitempty"`
	User             json.RawMessage `json:"user,omitempty"`
}

// RepositoryStatistics is a row in a team knowledge repository report. The SDK decodes numeric fields from numbers or decimal strings.
type RepositoryStatistics struct {
	BizDate                string          `json:"bizdate,omitempty"`
	RepoID                 int64           `json:"book_id,omitempty"`
	Slug                   string          `json:"slug,omitempty"`
	Name                   string          `json:"name,omitempty"`
	Type                   RepositoryType  `json:"type,omitempty"`
	IsPublic               json.RawMessage `json:"is_public,omitempty"`
	ContentUpdatedAtMS     int64           `json:"content_updated_at_ms,omitempty"`
	UserID                 int64           `json:"user_id,omitempty"`
	OrganizationID         int64           `json:"organization_id,omitempty"`
	DayReadCount           int64           `json:"day_read_count,omitempty"`
	DayWriteCount          int64           `json:"day_write_count,omitempty"`
	DayLikeCount           int64           `json:"day_like_count,omitempty"`
	PostCount              int64           `json:"post_count,omitempty"`
	WordCount              int64           `json:"word_count,omitempty"`
	WriteCount             int64           `json:"write_count,omitempty"`
	WriteCount30           int64           `json:"write_count_30,omitempty"`
	ReadCount              int64           `json:"read_count,omitempty"`
	ReadCount30            int64           `json:"read_count_30,omitempty"`
	ReadCount365           int64           `json:"read_count_365,omitempty"`
	LikeCount              int64           `json:"like_count,omitempty"`
	LikeCount7             int64           `json:"like_count_7,omitempty"`
	LikeCount30            int64           `json:"like_count_30,omitempty"`
	LikeCount365           int64           `json:"like_count_365,omitempty"`
	WatchCount             int64           `json:"watch_count,omitempty"`
	WatchCount7            int64           `json:"watch_count_7,omitempty"`
	WatchCount30           int64           `json:"watch_count_30,omitempty"`
	WatchCount365          int64           `json:"watch_count_365,omitempty"`
	CommentCount           int64           `json:"comment_count,omitempty"`
	CommentCount30         int64           `json:"comment_count_30,omitempty"`
	CommentCount365        int64           `json:"comment_count_365,omitempty"`
	LikeRankRate           float64         `json:"like_rank_rate,omitempty"`
	Popularity30           float64         `json:"popularity_30,omitempty"`
	DocCount               int64           `json:"doc_count,omitempty"`
	SheetCount             int64           `json:"sheet_count,omitempty"`
	BoardCount             int64           `json:"board_count,omitempty"`
	ShowCount              int64           `json:"show_count,omitempty"`
	ResourceCount          int64           `json:"resource_count,omitempty"`
	ArtboardCount          int64           `json:"artboard_count,omitempty"`
	AttachmentCount        int64           `json:"attachment_count,omitempty"`
	InteractionPeopleCount int64           `json:"interaction_people_count,omitempty"`
	ContentCount           int64           `json:"content_count,omitempty"`
	CollaborationCount     int64           `json:"collaboration_count,omitempty"`
	WorkingHours           float64         `json:"working_hours,omitempty"`
	Baike                  float64         `json:"baike,omitempty"`
	TableCount             int64           `json:"table_count,omitempty"`
}

// DocStatistics is a row in a team document report. The SDK decodes numeric fields from numbers or decimal strings.
type DocStatistics struct {
	BizDate          string          `json:"bizdate,omitempty"`
	RepoID           int64           `json:"book_id,omitempty"`
	DocID            int64           `json:"doc_id,omitempty"`
	Slug             string          `json:"slug,omitempty"`
	Title            string          `json:"title,omitempty"`
	Type             DocType         `json:"type,omitempty"`
	IsPublic         json.RawMessage `json:"is_public,omitempty"`
	CreatedAt        string          `json:"created_at,omitempty"`
	ContentUpdatedAt string          `json:"content_updated_at,omitempty"`
	UserID           int64           `json:"user_id,omitempty"`
	OrganizationID   int64           `json:"organization_id,omitempty"`
	DayReadCount     int64           `json:"day_read_count,omitempty"`
	DayWriteCount    int64           `json:"day_write_count,omitempty"`
	DayLikeCount     int64           `json:"day_like_count,omitempty"`
	WordCount        int64           `json:"word_count,omitempty"`
	WriteCount       int64           `json:"write_count,omitempty"`
	ReadCount        int64           `json:"read_count,omitempty"`
	ReadCount7       int64           `json:"read_count_7,omitempty"`
	ReadCount30      int64           `json:"read_count_30,omitempty"`
	ReadCount365     int64           `json:"read_count_365,omitempty"`
	LikeCount        int64           `json:"like_count,omitempty"`
	LikeCount7       int64           `json:"like_count_7,omitempty"`
	LikeCount30      int64           `json:"like_count_30,omitempty"`
	LikeCount365     int64           `json:"like_count_365,omitempty"`
	CommentCount     int64           `json:"comment_count,omitempty"`
	CommentCount30   int64           `json:"comment_count_30,omitempty"`
	CommentCount365  int64           `json:"comment_count_365,omitempty"`
	Popularity30     float64         `json:"popularity_30,omitempty"`
	AttachmentCount  int64           `json:"attachment_count,omitempty"`
	User             json.RawMessage `json:"user,omitempty"`
}

func (s *MemberStatistics) UnmarshalJSON(data []byte) error {
	type member MemberStatistics
	return decodeNumericFields(data, (*member)(s))
}

func (s *RepositoryStatistics) UnmarshalJSON(data []byte) error {
	type repository RepositoryStatistics
	return decodeNumericFields(data, (*repository)(s))
}

func (s *DocStatistics) UnmarshalJSON(data []byte) error {
	type document DocStatistics
	return decodeNumericFields(data, (*document)(s))
}
