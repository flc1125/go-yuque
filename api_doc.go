package yuque

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// DocService manages documents and their version history.
type DocService interface {
	// List returns a page of documents in a repository.
	List(ctx context.Context, repository RepoRef, options *ListDocsOptions, opts ...RequestOption) (*Page[*Document], *Response, error)

	// Create creates a document. Use Repos.UpdateTOC to add it to the table of contents.
	Create(ctx context.Context, repository RepoRef, request CreateDocRequest, opts ...RequestOption) (*Document, *Response, error)

	// Get fetches a document in a repository with optional table pagination.
	Get(ctx context.Context, repository RepoRef, document DocRef, request *GetDocOptions, opts ...RequestOption) (*Document, *Response, error)

	// GetByID fetches document details without a repository identifier.
	GetByID(ctx context.Context, docID int64, request *GetDocOptions, opts ...RequestOption) (*Document, *Response, error)

	// Update applies the supplied fields to a document.
	Update(ctx context.Context, repository RepoRef, document DocRef, request *UpdateDocRequest, opts ...RequestOption) (*Document, *Response, error)

	// Delete deletes a document in the specified repository.
	Delete(ctx context.Context, repository RepoRef, document DocRef, opts ...RequestOption) (*Document, *Response, error)

	// ListVersions returns up to 100 published versions, newest first.
	ListVersions(ctx context.Context, docID int64, opts ...RequestOption) (*Page[*DocVersion], *Response, error)

	// GetVersion returns the content of an individual published version.
	GetVersion(ctx context.Context, versionID int64, opts ...RequestOption) (*DocVersionDetail, *Response, error)
}

type docService struct {
	client *Client
}

type Document struct {
	ID               int64      `json:"id,omitempty"`
	Type             DocType    `json:"type,omitempty"`
	Slug             string     `json:"slug,omitempty"`
	Title            string     `json:"title,omitempty"`
	Description      string     `json:"description,omitempty"`
	Cover            string     `json:"cover,omitempty"`
	UserID           int64      `json:"user_id,omitempty"`
	RepoID           int64      `json:"book_id,omitempty"`
	LastEditorID     int64      `json:"last_editor_id,omitempty"`
	Public           AccessType `json:"public,omitempty"`
	Status           int        `json:"status,omitempty"`
	LikesCount       *int       `json:"likes_count,omitempty"`
	ReadCount        int        `json:"read_count,omitempty"`
	CommentsCount    *int       `json:"comments_count,omitempty"`
	WordCount        int        `json:"word_count,omitempty"`
	CreatedAt        time.Time  `json:"created_at,omitzero"`
	UpdatedAt        time.Time  `json:"updated_at,omitzero"`
	ContentUpdatedAt time.Time  `json:"content_updated_at,omitzero"`
	DeletedAt        time.Time  `json:"deleted_at,omitzero"`
	DeletedSlug      string     `json:"deleted_slug,omitempty"`
	PublishedAt      time.Time  `json:"published_at,omitzero"`
	FirstPublishedAt time.Time  `json:"first_published_at,omitzero"`
	User             *User      `json:"user,omitempty"`
	LastEditor       *User      `json:"last_editor,omitempty"`
	Hits             int        `json:"hits,omitempty"`

	// 以下字段是创建文档、获取文档详情等时才有的字段
	Format          *DocFormat  `json:"format,omitempty"`
	BodyDraft       *string     `json:"body_draft,omitempty"`
	Body            *string     `json:"body,omitempty"`
	BodySheet       *string     `json:"body_sheet,omitempty"`
	BodyTable       *string     `json:"body_table,omitempty"`
	BodyHTML        *string     `json:"body_html,omitempty"`
	BodyLake        *string     `json:"body_lake,omitempty"`
	Repository      *Repository `json:"book,omitempty"`
	Creator         *User       `json:"creator,omitempty"`
	Tags            []*DocTag   `json:"tags,omitempty"`
	LatestVersionID int64       `json:"latest_version_id,omitempty"`
}

// UnmarshalJSON accepts numeric or string status codes and both tag representations.
func (d *Document) UnmarshalJSON(data []byte) error {
	type doc Document
	wire := struct {
		*doc
		Status json.RawMessage    `json:"status"`
		Tags   oneOrMany[*DocTag] `json:"tags"`
	}{
		doc:  (*doc)(d),
		Tags: d.Tags,
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if err := decodeJSONNumber(wire.Status, &d.Status); err != nil {
		return fmt.Errorf("decode document status: %w", err)
	}
	d.Tags = wire.Tags
	return nil
}

type DocTag struct {
	ID        int64     `json:"id,omitempty"`
	Title     string    `json:"title,omitempty"`
	DocID     int64     `json:"doc_id,omitempty"`
	RepoID    int64     `json:"book_id,omitempty"`
	UserID    int64     `json:"user_id,omitempty"`
	CreatedAt time.Time `json:"created_at,omitzero"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

func (s *docService) List(ctx context.Context, repository RepoRef, options *ListDocsOptions, opts ...RequestOption) (*Page[*Document], *Response, error) {
	path, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return listPage[*Document](ctx, s.client, path+"/docs", options, opts)
}

type ListDocsOptions struct {
	// 偏移量 [分页参数]
	Offset *int `url:"offset,omitempty"`

	// 每页数量 [分页参数]
	Limit *int `url:"limit,omitempty"`

	// 返回已删除文档。
	Deleted *bool `url:"deleted,omitempty"`

	// 仅返回此时间点及之后变更的文档。
	ChangedAtGTE *time.Time `url:"changed_at_gte,omitempty" layout:"2006-01-02T15:04:05.000Z07:00"`

	// 获取的额外字段, 多个字段以逗号分隔
	//
	// 注意: 每页数量超过 100 本字段会失效
	//
	// 支持的字段有:
	//
	// hits: 文档阅读数
	// tags: 标签
	// latest_version_id: 最新已发版本 ID
	OptionalProperties *string `url:"optional_properties,omitempty"`
}

func (s *docService) Create(ctx context.Context, repository RepoRef, request CreateDocRequest, opts ...RequestOption) (*Document, *Response, error) {
	path, err := repository.path()
	if err != nil {
		return nil, nil, err
	}
	return execute[*Document](ctx, s.client, http.MethodPost, path+"/docs", request, opts)
}

// GetDocOptions controls table pagination when fetching document details.
type GetDocOptions struct {
	Page     *int `url:"page,omitempty"`
	PageSize *int `url:"page_size,omitempty"`
}

func (s *docService) Get(ctx context.Context, repository RepoRef, document DocRef, request *GetDocOptions, opts ...RequestOption) (*Document, *Response, error) {
	path, err := docPath(repository, document)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Document](ctx, s.client, http.MethodGet, path, request, opts)
}

func (s *docService) GetByID(ctx context.Context, docID int64, request *GetDocOptions, opts ...RequestOption) (*Document, *Response, error) {
	id, err := numericSegment(docID)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Document](ctx, s.client, http.MethodGet, "repos/docs/"+id, request, opts)
}

func (s *docService) Update(ctx context.Context, repository RepoRef, document DocRef, request *UpdateDocRequest, opts ...RequestOption) (*Document, *Response, error) {
	if request == nil {
		return nil, nil, errors.New("document update request is required")
	}
	path, err := docPath(repository, document)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Document](ctx, s.client, http.MethodPut, path, request, opts)
}

func (s *docService) Delete(ctx context.Context, repository RepoRef, document DocRef, opts ...RequestOption) (*Document, *Response, error) {
	path, err := docPath(repository, document)
	if err != nil {
		return nil, nil, err
	}
	return execute[*Document](ctx, s.client, http.MethodDelete, path, nil, opts)
}

func docPath(repository RepoRef, document DocRef) (string, error) {
	repo, err := repository.path()
	if err != nil {
		return "", err
	}
	id, err := document.segment()
	if err != nil {
		return "", err
	}
	return repo + "/docs/" + id, nil
}

type CreateDocRequest struct {
	Slug   *string     `json:"slug,omitempty"`   // 路径
	Title  *string     `json:"title,omitempty"`  // 标题，默认：无标题
	Public *AccessType `json:"public,omitempty"` // 公开性 (0:私密, 1:公开, 2:企业内公开) 不填则继承知识库的公开性
	Format *DocFormat  `json:"format,omitempty"` // 内容格式 (markdown:Markdown 格式, html:HTML 标准格式, lake:语雀 Lake 格式) 不填则默认为 markdown
	Body   string      `json:"body"`             // 正文内容
}

// UpdateDocRequest distinguishes omitted fields from explicit zero or empty values.
type UpdateDocRequest struct {
	Slug   *string     `json:"slug,omitempty"`
	Title  *string     `json:"title,omitempty"`
	Public *AccessType `json:"public,omitempty"`
	Format *DocFormat  `json:"format,omitempty"`
	Body   *string     `json:"body,omitempty"`
}
