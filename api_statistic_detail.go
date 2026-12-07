package yuque

import "encoding/json"

// MemberStatistics is a row in a team member report. Numeric fields may be quoted.
type MemberStatistics struct {
	BizDate          string          `json:"bizdate,omitempty"`
	UserID           json.Number     `json:"user_id,omitempty"`
	GroupID          json.Number     `json:"group_id,omitempty"`
	OrganizationID   json.Number     `json:"organization_id,omitempty"`
	WriteCount       json.Number     `json:"write_count,omitempty"`
	WriteCount30     json.Number     `json:"write_count_30,omitempty"`
	WriteCount365    json.Number     `json:"write_count_365,omitempty"`
	WriteDocCount    json.Number     `json:"write_doc_count,omitempty"`
	WriteDocCount30  json.Number     `json:"write_doc_count_30,omitempty"`
	WriteDocCount365 json.Number     `json:"write_doc_count_365,omitempty"`
	ReadCount        json.Number     `json:"read_count,omitempty"`
	ReadCount30      json.Number     `json:"read_count_30,omitempty"`
	ReadCount365     json.Number     `json:"read_count_365,omitempty"`
	LikeCount        json.Number     `json:"like_count,omitempty"`
	LikeCount30      json.Number     `json:"like_count_30,omitempty"`
	LikeCount365     json.Number     `json:"like_count_365,omitempty"`
	User             json.RawMessage `json:"user,omitempty"`
}

// BookStatistics is a row in a team knowledge repository report. Numeric fields may be quoted.
type BookStatistics struct {
	BizDate                string          `json:"bizdate,omitempty"`
	BookID                 json.Number     `json:"book_id,omitempty"`
	Slug                   string          `json:"slug,omitempty"`
	Name                   string          `json:"name,omitempty"`
	Type                   BookType        `json:"type,omitempty"`
	IsPublic               json.RawMessage `json:"is_public,omitempty"`
	ContentUpdatedAtMS     json.Number     `json:"content_updated_at_ms,omitempty"`
	UserID                 json.Number     `json:"user_id,omitempty"`
	OrganizationID         json.Number     `json:"organization_id,omitempty"`
	DayReadCount           json.Number     `json:"day_read_count,omitempty"`
	DayWriteCount          json.Number     `json:"day_write_count,omitempty"`
	DayLikeCount           json.Number     `json:"day_like_count,omitempty"`
	PostCount              json.Number     `json:"post_count,omitempty"`
	WordCount              json.Number     `json:"word_count,omitempty"`
	WriteCount             json.Number     `json:"write_count,omitempty"`
	WriteCount30           json.Number     `json:"write_count_30,omitempty"`
	ReadCount              json.Number     `json:"read_count,omitempty"`
	ReadCount30            json.Number     `json:"read_count_30,omitempty"`
	ReadCount365           json.Number     `json:"read_count_365,omitempty"`
	LikeCount              json.Number     `json:"like_count,omitempty"`
	LikeCount7             json.Number     `json:"like_count_7,omitempty"`
	LikeCount30            json.Number     `json:"like_count_30,omitempty"`
	LikeCount365           json.Number     `json:"like_count_365,omitempty"`
	WatchCount             json.Number     `json:"watch_count,omitempty"`
	WatchCount7            json.Number     `json:"watch_count_7,omitempty"`
	WatchCount30           json.Number     `json:"watch_count_30,omitempty"`
	WatchCount365          json.Number     `json:"watch_count_365,omitempty"`
	CommentCount           json.Number     `json:"comment_count,omitempty"`
	CommentCount30         json.Number     `json:"comment_count_30,omitempty"`
	CommentCount365        json.Number     `json:"comment_count_365,omitempty"`
	LikeRankRate           json.Number     `json:"like_rank_rate,omitempty"`
	Popularity30           json.Number     `json:"popularity_30,omitempty"`
	DocCount               json.Number     `json:"doc_count,omitempty"`
	SheetCount             json.Number     `json:"sheet_count,omitempty"`
	BoardCount             json.Number     `json:"board_count,omitempty"`
	ShowCount              json.Number     `json:"show_count,omitempty"`
	ResourceCount          json.Number     `json:"resource_count,omitempty"`
	ArtboardCount          json.Number     `json:"artboard_count,omitempty"`
	AttachmentCount        json.Number     `json:"attachment_count,omitempty"`
	InteractionPeopleCount json.Number     `json:"interaction_people_count,omitempty"`
	ContentCount           json.Number     `json:"content_count,omitempty"`
	CollaborationCount     json.Number     `json:"collaboration_count,omitempty"`
	WorkingHours           json.Number     `json:"working_hours,omitempty"`
	Baike                  json.Number     `json:"baike,omitempty"`
	TableCount             json.Number     `json:"table_count,omitempty"`
}

// DocStatistics is a row in a team document report. Numeric fields may be quoted.
type DocStatistics struct {
	BizDate          string          `json:"bizdate,omitempty"`
	BookID           json.Number     `json:"book_id,omitempty"`
	DocID            json.Number     `json:"doc_id,omitempty"`
	Slug             string          `json:"slug,omitempty"`
	Title            string          `json:"title,omitempty"`
	Type             DocType         `json:"type,omitempty"`
	IsPublic         json.RawMessage `json:"is_public,omitempty"`
	CreatedAt        string          `json:"created_at,omitempty"`
	ContentUpdatedAt string          `json:"content_updated_at,omitempty"`
	UserID           json.Number     `json:"user_id,omitempty"`
	OrganizationID   json.Number     `json:"organization_id,omitempty"`
	DayReadCount     json.Number     `json:"day_read_count,omitempty"`
	DayWriteCount    json.Number     `json:"day_write_count,omitempty"`
	DayLikeCount     json.Number     `json:"day_like_count,omitempty"`
	WordCount        json.Number     `json:"word_count,omitempty"`
	WriteCount       json.Number     `json:"write_count,omitempty"`
	ReadCount        json.Number     `json:"read_count,omitempty"`
	ReadCount7       json.Number     `json:"read_count_7,omitempty"`
	ReadCount30      json.Number     `json:"read_count_30,omitempty"`
	ReadCount365     json.Number     `json:"read_count_365,omitempty"`
	LikeCount        json.Number     `json:"like_count,omitempty"`
	LikeCount7       json.Number     `json:"like_count_7,omitempty"`
	LikeCount30      json.Number     `json:"like_count_30,omitempty"`
	LikeCount365     json.Number     `json:"like_count_365,omitempty"`
	CommentCount     json.Number     `json:"comment_count,omitempty"`
	CommentCount30   json.Number     `json:"comment_count_30,omitempty"`
	CommentCount365  json.Number     `json:"comment_count_365,omitempty"`
	Popularity30     json.Number     `json:"popularity_30,omitempty"`
	AttachmentCount  json.Number     `json:"attachment_count,omitempty"`
	User             json.RawMessage `json:"user,omitempty"`
}
