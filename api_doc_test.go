package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocService_GetDocs(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/repos/org/book/docs", r.URL.Path)
		assert.Equal(t, "0", r.URL.Query().Get("offset"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		assert.Equal(t, "hits,tags", r.URL.Query().Get("optional_properties"))
		assert.Equal(t, "false", r.URL.Query().Get("deleted"))
		assert.Equal(t, "2026-07-22T08:31:30.123Z", r.URL.Query().Get("changed_at_gte"))

		_, _ = w.Write(loadData(t, "internal/testdata/api/doc/get_docs.json"))
	}))

	resp, _, err := client.DocService.GetDocs(ctx, "org/book", &GetDocsRequest{
		Offset:             new(0),
		Limit:              new(10),
		Deleted:            new(false),
		ChangedAtGTE:       new(mustParseTime(t, "2026-07-22T08:31:30.123Z")),
		OptionalProperties: new("hits,tags"),
	})
	require.NoError(t, err)

	assert.Equal(t, 53, resp.Total)
	assert.Len(t, resp.Docs, 2)

	doc := resp.Docs[0]
	assert.Equal(t, 200952222, doc.ID)
	assert.Equal(t, "会议室演示", doc.Title)
	assert.Equal(t, DocTypeDoc, doc.Type)
}

func TestDocService_GetDocWithPagination(t *testing.T) {
	tests := []struct {
		name   string
		bookID any
		path   string
	}{
		{"by ID", nil, "/repos/docs/42"},
		{"by book and ID", int64(12), "/repos/12/docs/42"},
		{"by namespace and ID", "team/book", "/repos/team/book/docs/42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, tt.path, r.URL.Path)
				assert.Equal(t, "2", r.URL.Query().Get("page"))
				assert.Equal(t, "25", r.URL.Query().Get("page_size"))
				fmt.Fprint(w, `{"data":{"id":42,"status":"1","tags":{"id":9}}}`) //nolint:errcheck
			}))

			query := &GetDocRequest{Page: new(2), PageSize: new(25)}
			var doc *Doc
			var err error
			if tt.bookID == nil {
				doc, _, err = client.DocService.GetDocByID(ctx, 42, query)
			} else {
				doc, _, err = client.DocService.GetDocWithQuery(ctx, tt.bookID, 42, query)
			}
			require.NoError(t, err)
			assert.Equal(t, 1, doc.Status)
			require.Len(t, doc.Tags, 1)
			assert.Equal(t, 9, doc.Tags[0].ID)
		})
	}
}

func TestDocService_WriteAndVersions(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "PUT /repos/team/book/docs/guide":
			var body map[string]any
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			assert.Equal(t, map[string]any{"public": float64(0), "body": ""}, body)
			fmt.Fprint(w, `{"data":{"id":42}}`) //nolint:errcheck
		case "DELETE /repos/12/docs/42":
			fmt.Fprint(w, `{"data":{"id":42}}`) //nolint:errcheck
		case "GET /doc_versions":
			assert.Equal(t, "42", r.URL.Query().Get("doc_id"))
			fmt.Fprint(w, `{"data":[{"id":99,"doc_id":42}]}`) //nolint:errcheck
		case "GET /doc_versions/99":
			fmt.Fprint(w, `{"data":{"id":99,"doc_id":42,"body_md":"old content"}}`) //nolint:errcheck
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	_, _, err := client.DocService.CreateDoc(ctx, 12, &CreateDocRequest{})
	require.ErrorContains(t, err, "body is required")

	doc, _, err := client.DocService.UpdateDoc(ctx, "team/book", "guide",
		&UpdateDocRequest{Public: new(AccessTypePrivate), Body: new("")})
	require.NoError(t, err)
	assert.Equal(t, 42, doc.ID)

	doc, _, err = client.DocService.DeleteDoc(ctx, 12, 42)
	require.NoError(t, err)
	assert.Equal(t, 42, doc.ID)

	versions, _, err := client.DocService.GetDocVersions(ctx, 42)
	require.NoError(t, err)
	require.Len(t, versions, 1)
	version, _, err := client.DocService.GetDocVersion(ctx, versions[0].ID)
	require.NoError(t, err)
	assert.Equal(t, int64(42), version.DocID)
	assert.Equal(t, "old content", version.BodyMD)
}

func TestDocService_CreateDocs(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)

		var req CreateDocRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		assert.Equal(t, "test", *req.Slug)
		assert.Equal(t, "无标题", *req.Title)
		assert.Equal(t, AccessTypePrivate, *req.Public)
		assert.Equal(t, DocFormatMarkdown, *req.Format)
		assert.Equal(t, "string", *req.Body)

		_, _ = w.Write(loadData(t, "internal/testdata/api/doc/create_doc.json"))
	}))

	doc, _, err := client.DocService.CreateDoc(ctx, "org/book", &CreateDocRequest{
		Slug:   new("test"),
		Title:  new("无标题"),
		Public: new(AccessTypePrivate),
		Format: new(DocFormatMarkdown),
		Body:   new("string"),
	})
	require.NoError(t, err)

	assert.Equal(t, &Doc{
		ID:               20751111,
		Type:             DocTypeDoc,
		Slug:             "string",
		Title:            "无标题",
		Description:      "",
		Cover:            "",
		UserID:           12222,
		BookID:           1292222,
		LastEditorID:     12222,
		Format:           new(DocFormatMarkdown),
		BodyDraft:        new(""),
		Body:             new("string"),
		BodyHTML:         new("<p>string</p>\n"),
		Public:           AccessTypePrivate,
		Status:           1,
		LikesCount:       nil,
		ReadCount:        0,
		CommentsCount:    nil,
		WordCount:        1,
		CreatedAt:        mustParseTime(t, "2025-02-25T13:40:06.701Z"),
		UpdatedAt:        mustParseTime(t, "2025-02-25T13:40:06.701Z"),
		ContentUpdatedAt: mustParseTime(t, "2025-02-25T13:40:07.000Z"),
		PublishedAt:      mustParseTime(t, "2025-02-25T13:40:06.662Z"),
		FirstPublishedAt: mustParseTime(t, "2025-02-25T13:40:06.662Z"),
		Hits:             0,
	}, doc)
}

func TestDocService_CreateTOCs(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/repos/org/book/toc", r.URL.Path)

		_, _ = w.Write(loadData(t, "internal/testdata/api/doc/get_tocs.json"))
	}))

	tocs, _, err := client.DocService.GetTOCs(ctx, "org/book")
	require.NoError(t, err)
	require.Len(t, tocs, 2)

	assert.Contains(t, tocs, &TOC{
		UUID:        "5wNEEZX3KK_hwec1",
		Type:        TOCTypeDoc,
		Title:       "团队建设",
		URL:         "akc74cm47w1kpi9g",
		Slug:        "akc74cm47w1kpi9g",
		ID:          163724494,
		DocID:       163724494,
		Level:       0,
		Depth:       1,
		OpenWindow:  1,
		Visible:     0,
		PrevUUID:    "",
		SiblingUUID: "XmljcRk3475oflnH",
		ChildUUID:   "ZNUPE7oxf-FP_WbQ",
		ParentUUID:  "",
	}, tocs)

	assert.Contains(t, tocs, &TOC{
		UUID:        "XmljcRk3475oflnH",
		Type:        TOCTypeDoc,
		Title:       "团队文化",
		URL:         "tti0lofsdvypikku",
		Slug:        "tti0lofsdvypikku",
		ID:          0,
		DocID:       0,
		Level:       0,
		Depth:       1,
		OpenWindow:  1,
		Visible:     1,
		PrevUUID:    "5wNEEZX3KK_hwec1",
		SiblingUUID: "Rj13VAHZwhw00nCn",
		ChildUUID:   "",
		ParentUUID:  "",
	}, tocs)
}

func TestDocService_GetDoc(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/repos/org/book/docs/200952222", r.URL.Path)

		_, _ = w.Write(loadData(t, "internal/testdata/api/doc/get_doc.json"))
	}))

	doc, _, err := client.DocService.GetDoc(ctx, "org/book", 200952222)
	require.NoError(t, err)

	// 验证基本字段
	assert.Equal(t, 200952222, doc.ID)
	assert.Equal(t, DocTypeDoc, doc.Type)
	assert.Equal(t, "gvbblbqbgmzmew75", doc.Slug)
	assert.Equal(t, "会议室演示", doc.Title)
	assert.Equal(t, AccessTypePrivate, doc.Public)
	assert.Equal(t, 757, doc.WordCount)
	assert.Equal(t, 128, doc.ReadCount)

	// 验证正文内容
	require.NotNil(t, doc.Body)
	assert.Equal(t, "# 会议室演示\n\n这是文档正文内容", *doc.Body)
	require.NotNil(t, doc.BodyHTML)
	assert.Contains(t, *doc.BodyHTML, "<h1>会议室演示</h1>")
	require.NotNil(t, doc.Format)
	assert.Equal(t, DocFormatMarkdown, *doc.Format)

	// 验证用户信息
	require.NotNil(t, doc.User)
	assert.Equal(t, 181111, doc.User.ID)
	assert.Equal(t, "张三", doc.User.Name)

	// 验证知识库信息
	require.NotNil(t, doc.Book)
	assert.Equal(t, 1292222, doc.Book.ID)
	assert.Equal(t, "新人指南", doc.Book.Name)

	// 验证标签
	require.Len(t, doc.Tags, 2)
	assert.Equal(t, "入门", doc.Tags[0].Title)
	assert.Equal(t, "教程", doc.Tags[1].Title)

	// 验证时间字段
	assert.Equal(t, mustParseTime(t, "2025-01-02T01:29:30.000Z"), doc.CreatedAt)
	assert.Equal(t, mustParseTime(t, "2025-02-08T03:26:48.000Z"), doc.UpdatedAt)
}
