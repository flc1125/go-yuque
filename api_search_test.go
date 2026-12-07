package yuque

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSearchService_Search(t *testing.T) {
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/search", r.URL.Path)
		query := r.URL.Query()
		assert.Equal(t, "中文 guide", query.Get("q"))
		assert.Equal(t, "team/guides", query.Get("scope"))
		assert.Equal(t, "3", query.Get("page"))
		assert.Equal(t, "author", query.Get("creator"))
		switch query.Get("type") {
		case "doc":
			const body = `{"meta":{"total":43,"pageNo":3,"pageSize":20},"data":[{"type":"doc","target":{"id":21,"type":"HtmlDoc","status":"1"}}]}`
			fmt.Fprint(w, body) //nolint:errcheck
		case "repo":
			fmt.Fprint(w, `{"meta":{"total":43},"data":[{"type":"repo","target":{"id":22,"namespace":"team/guides"}}]}`) //nolint:errcheck
		default:
			t.Errorf("unexpected search type %q", query.Get("type"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))

	request := SearchRequest{Query: "中文 guide", Scope: "team/guides", Page: new(3), Creator: "author"}
	_, _, err := client.SearchService.Search(ctx, &request)
	require.ErrorContains(t, err, "search type")

	request.Type = SearchTypeDoc
	results, _, err := client.SearchService.Search(ctx, &request)
	require.NoError(t, err)
	require.Len(t, results.Results, 1)
	require.NotNil(t, results.Meta)
	assert.Equal(t, Meta{Total: 43, PageNo: 3, PageSize: 20}, *results.Meta)
	doc, err := results.Results[0].Document()
	require.NoError(t, err)
	require.NotNil(t, doc)
	assert.Equal(t, DocTypeHTMLDoc, doc.Type)
	assert.Equal(t, 1, doc.Status)

	request.Type = SearchTypeRepo
	results, _, err = client.SearchService.Search(ctx, &request)
	require.NoError(t, err)
	require.Len(t, results.Results, 1)
	book, err := results.Results[0].Repository()
	require.NoError(t, err)
	require.NotNil(t, book)
	assert.Equal(t, "team/guides", book.Namespace)
}
