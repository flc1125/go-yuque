package yuque_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	yuque "github.com/flc1125/go-yuque"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type routeContract struct {
	Query         []string `json:"query"`
	RequiredQuery []string `json:"requiredQuery"`
	Body          []string `json:"body"`
	RequiredBody  []string `json:"requiredBody"`
}

type contractVerifier struct {
	t      *testing.T
	routes map[string]routeContract
	seen   map[string]bool
	status int
	key    string
	path   string
	data   string
}

func (v *contractVerifier) expect(method, pattern, path, data string) {
	v.t.Helper()
	require.Empty(v.t, v.key, "previous route did not reach the transport")
	v.key = method + " /api/v2" + pattern
	v.path = "/api/v2" + path
	v.data = data
	require.Contains(v.t, v.routes, v.key)
	require.False(v.t, v.seen[v.key], "duplicate route %s", v.key)
}

func (v *contractVerifier) checkResult(result any, response *yuque.Response, err error) {
	v.t.Helper()
	require.Empty(v.t, v.key, "route did not reach the transport")
	require.NotNil(v.t, response)
	require.Equal(v.t, v.status, response.StatusCode)
	require.Equal(v.t, "contract-request", response.Header.Get("X-Request-Id"))
	if v.status == http.StatusOK {
		require.NoError(v.t, err)
		return
	}
	require.Nil(v.t, result)
	var apiErr *yuque.APIError
	require.ErrorAs(v.t, err, &apiErr)
	assert.Equal(v.t, v.status, apiErr.StatusCode)
	assert.Equal(v.t, "forbidden", apiErr.Code)
	assert.Equal(v.t, "permission denied", apiErr.Message)
}

func (v *contractVerifier) RoundTrip(r *http.Request) (*http.Response, error) {
	require.NotEmpty(v.t, v.key, "unexpected %s %s", r.Method, r.URL.Path)
	method, _, _ := strings.Cut(v.key, " ")
	assert.Equal(v.t, method, r.Method, v.key)
	assert.Equal(v.t, v.path, r.URL.EscapedPath(), v.key)
	assert.Equal(v.t, "contract-token", r.Header.Get("X-Auth-Token"))
	contract := v.routes[v.key]
	query := r.URL.Query()
	for name := range query {
		assert.Contains(v.t, contract.Query, name, v.key)
	}
	for _, name := range contract.RequiredQuery {
		assert.True(v.t, query.Has(name), "missing %s in %s", name, v.key)
	}
	v.checkBody(r, contract)

	v.seen[v.key] = true
	v.key = ""
	body := `{"success":true,"data":` + v.data + "}"
	if v.status == http.StatusForbidden {
		body = `{"code":"forbidden","message":"permission denied"}`
	}
	return &http.Response{
		StatusCode: v.status,
		Header:     http.Header{"X-Request-Id": {"contract-request"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func (v *contractVerifier) checkBody(r *http.Request, contract routeContract) {
	if r.Body == nil {
		assert.Empty(v.t, contract.RequiredBody, "missing body for %s", v.key)
		return
	}
	defer r.Body.Close() //nolint:errcheck
	assert.Equal(v.t, "application/json", r.Header.Get("Content-Type"))
	var body map[string]json.RawMessage
	require.NoError(v.t, json.NewDecoder(r.Body).Decode(&body))
	for name := range body {
		assert.Contains(v.t, contract.Body, name, v.key)
	}
	for _, name := range contract.RequiredBody {
		assert.Contains(v.t, body, name, v.key)
	}
}

func TestOpenAPIContract(t *testing.T) {
	content, err := os.ReadFile("internal/testdata/openapi-contract.json")
	require.NoError(t, err)
	var snapshot struct {
		Operations map[string]routeContract `json:"operations"`
	}
	require.NoError(t, json.Unmarshal(content, &snapshot))
	require.Len(t, snapshot.Operations, 45)

	for _, scenario := range []struct {
		name   string
		status int
	}{
		{"success", http.StatusOK},
		{"permission denied", http.StatusForbidden},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			verify := &contractVerifier{
				t: t, routes: snapshot.Operations, seen: make(map[string]bool), status: scenario.status,
			}
			verify.checkRoutes()
		})
	}
}

func (v *contractVerifier) checkRoutes() {
	t := v.t
	client, err := yuque.NewClient("contract-token",
		yuque.WithBaseURL("https://contract.invalid/api/v2/"),
		yuque.WithHTTPClient(&http.Client{Transport: v}),
		yuque.WithRetryPolicy(yuque.RetryPolicy{}),
	)
	require.NoError(t, err)

	ctx := t.Context()
	checkAccountRoutes(ctx, client, v)
	checkOwnerRoutes(ctx, client, v)
	checkRepositoryRoutes(ctx, client, v)
	checkDocLookupRoutes(ctx, client, v)
	checkStatisticsRoutes(ctx, client, v)
	checkExtensionRoutes(ctx, client, v)

	var missing []string
	for key := range v.routes {
		if !v.seen[key] {
			missing = append(missing, key)
		}
	}
	slices.Sort(missing)
	assert.Empty(t, missing)
}

func checkAccountRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	group := yuque.AccountByLogin("team")
	user := yuque.AccountByID(5)

	v.expect("GET", "/hello", "/hello", `{}`)
	v.checkResult(c.Users.Ping(ctx))
	v.expect("GET", "/user", "/user", `{}`)
	v.checkResult(c.Users.Me(ctx))
	v.expect("GET", "/search", "/search", `[]`)
	v.checkResult(c.Search(ctx, &yuque.SearchRequest{Query: "guide", Type: yuque.SearchTypeDoc}))
	v.expect("GET", "/users/{id}/groups", "/users/5/groups", `[]`)
	v.checkResult(c.Users.ListGroups(ctx, user, nil))
	v.expect("GET", "/groups/{login}/users", "/groups/team/users", `[]`)
	v.checkResult(c.Groups.ListMembers(ctx, group, nil))
	v.expect("PUT", "/groups/{login}/users/{id}", "/groups/team/users/5", `{}`)
	v.checkResult(c.Groups.UpdateMember(ctx, group, user, &yuque.UpdateGroupMemberRequest{Role: new(yuque.GroupRoleAdmin)}))
	v.expect("DELETE", "/groups/{login}/users/{id}", "/groups/team/users/5", `{}`)
	v.checkResult(c.Groups.DeleteMember(ctx, group, user))
}

func checkOwnerRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	group := yuque.AccountByLogin("team")
	user := yuque.AccountByID(5)
	create := yuque.CreateRepoRequest{Name: "Handbook", Slug: "handbook"}

	v.expect("GET", "/groups/{login}/repos", "/groups/team/repos", `[]`)
	v.checkResult(c.Repos.ListForGroup(ctx, group, nil))
	v.expect("POST", "/groups/{login}/repos", "/groups/team/repos", `{}`)
	v.checkResult(c.Repos.CreateForGroup(ctx, group, create))
	v.expect("GET", "/users/{login}/repos", "/users/5/repos", `[]`)
	v.checkResult(c.Repos.ListForUser(ctx, user, nil))
	v.expect("POST", "/users/{login}/repos", "/users/5/repos", `{}`)
	v.checkResult(c.Repos.CreateForUser(ctx, user, create))
}

func checkRepositoryRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	for _, repo := range []struct {
		ref     yuque.RepoRef
		pattern string
		path    string
	}{
		{yuque.RepoByID(42), "/repos/{book_id}", "/repos/42"},
		{yuque.RepoBySlug("team", "book"), "/repos/{group_login}/{book_slug}", "/repos/team/book"},
	} {
		doc := yuque.DocByID(17)
		v.expect("GET", repo.pattern, repo.path, `{}`)
		v.checkResult(c.Repos.Get(ctx, repo.ref))
		v.expect("PUT", repo.pattern, repo.path, `{}`)
		v.checkResult(c.Repos.Update(ctx, repo.ref, &yuque.UpdateRepoRequest{}))
		v.expect("DELETE", repo.pattern, repo.path, `{}`)
		v.checkResult(c.Repos.Delete(ctx, repo.ref))
		v.expect("GET", repo.pattern+"/docs", repo.path+"/docs", `[]`)
		v.checkResult(c.Docs.List(ctx, repo.ref, nil))
		v.expect("POST", repo.pattern+"/docs", repo.path+"/docs", `{}`)
		v.checkResult(c.Docs.Create(ctx, repo.ref, yuque.CreateDocRequest{Body: "guide"}))
		v.expect("GET", repo.pattern+"/docs/{id}", repo.path+"/docs/17", `{}`)
		v.checkResult(c.Docs.Get(ctx, repo.ref, doc, nil))
		v.expect("PUT", repo.pattern+"/docs/{id}", repo.path+"/docs/17", `{}`)
		v.checkResult(c.Docs.Update(ctx, repo.ref, doc, &yuque.UpdateDocRequest{}))
		v.expect("DELETE", repo.pattern+"/docs/{id}", repo.path+"/docs/17", `{}`)
		v.checkResult(c.Docs.Delete(ctx, repo.ref, doc))
		v.expect("GET", repo.pattern+"/toc", repo.path+"/toc", `[]`)
		v.checkResult(c.Repos.GetTOC(ctx, repo.ref))
		v.expect("PUT", repo.pattern+"/toc", repo.path+"/toc", `[]`)
		v.checkResult(c.Repos.UpdateTOC(ctx, repo.ref, &yuque.UpdateTOCRequest{
			Action: yuque.TOCActionAppend, ActionMode: yuque.TOCActionModeChild, Type: yuque.TOCTypeDoc, DocIDs: []int64{17},
		}))
	}
}

func checkDocLookupRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	v.expect("GET", "/repos/docs/{id}", "/repos/docs/17", `{}`)
	v.checkResult(c.Docs.GetByID(ctx, 17, nil))
	v.expect("GET", "/doc_versions", "/doc_versions", `[]`)
	v.checkResult(c.Docs.ListVersions(ctx, 17))
	v.expect("GET", "/doc_versions/{id}", "/doc_versions/9", `{}`)
	v.checkResult(c.Docs.GetVersion(ctx, 9))
}

func checkStatisticsRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	group := yuque.AccountByLogin("team")
	v.expect("GET", "/groups/{login}/statistics", "/groups/team/statistics", `{}`)
	v.checkResult(c.Statistics.Summary(ctx, group))
	v.expect("GET", "/groups/{login}/statistics/members", "/groups/team/statistics/members", `{"members":[]}`)
	v.checkResult(c.Statistics.ListMembers(ctx, group, nil))
	v.expect("GET", "/groups/{login}/statistics/books", "/groups/team/statistics/books", `{"books":[]}`)
	v.checkResult(c.Statistics.ListRepos(ctx, group, nil))
	v.expect("GET", "/groups/{login}/statistics/docs", "/groups/team/statistics/docs", `{"docs":[]}`)
	v.checkResult(c.Statistics.ListDocs(ctx, group, nil))
}

func checkExtensionRoutes(ctx context.Context, c *yuque.Client, v *contractVerifier) {
	v.expect("GET", "/notes", "/notes", `{"notes":[],"has_more":false}`)
	v.checkResult(c.Notes.List(ctx, nil))
	v.expect("POST", "/notes", "/notes", `{}`)
	v.checkResult(c.Notes.Create(ctx, yuque.CreateNoteRequest{Body: "guide"}))
	v.expect("GET", "/notes/{id}", "/notes/3", `{}`)
	v.checkResult(c.Notes.Get(ctx, 3))
	v.expect("PUT", "/notes/{id}", "/notes/3", `{"data":{}}`)
	v.checkResult(c.Notes.Update(ctx, 3, &yuque.UpdateNoteRequest{}))

	doc := yuque.BoardDocument{DocID: 17}
	v.expect("GET", "/yfm/boards", "/yfm/boards", `{}`)
	v.checkResult(c.Boards.Get(ctx, &yuque.GetBoardRequest{BoardDocument: doc, ResourceID: "board"}))
	v.expect("POST", "/yfm/boards", "/yfm/boards", `{}`)
	v.checkResult(c.Boards.Create(ctx, &yuque.CreateBoardRequest{BoardDocument: doc, Type: yuque.BoardTypeMindMap, DSL: "Root"}))
	v.expect("PUT", "/yfm/boards", "/yfm/boards", `{}`)
	v.checkResult(c.Boards.Update(ctx, &yuque.UpdateBoardRequest{BoardDocument: doc, ResourceID: "board", Text: new("Root")}))
}
