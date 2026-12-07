package yuque

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepoService_OwnerRoutes(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		list   func(*RepoService, *ListReposOptions) (*Page[*Repository], *Response, error)
		create func(*RepoService, CreateRepoRequest) (*Repository, *Response, error)
	}{
		{
			name: "personal", path: "/users/17/repos",
			list: func(s *RepoService, query *ListReposOptions) (*Page[*Repository], *Response, error) {
				return s.ListForUser(ctx, AccountByID(17), query)
			},
			create: func(s *RepoService, input CreateRepoRequest) (*Repository, *Response, error) {
				return s.CreateForUser(ctx, AccountByID(17), input)
			},
		},
		{
			name: "team", path: "/groups/team/repos",
			list: func(s *RepoService, query *ListReposOptions) (*Page[*Repository], *Response, error) {
				return s.ListForGroup(ctx, AccountByLogin("team"), query)
			},
			create: func(s *RepoService, input CreateRepoRequest) (*Repository, *Response, error) {
				return s.CreateForGroup(ctx, AccountByLogin("team"), input)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.path, r.URL.Path)
				switch r.Method {
				case http.MethodGet:
					assert.Equal(t, "0", r.URL.Query().Get("offset"))
					assert.Equal(t, "5", r.URL.Query().Get("limit"))
					assert.Equal(t, "Book", r.URL.Query().Get("type"))
					assert.Equal(t, "create_doc", r.URL.Query().Get("filterByAbility"))
					fmt.Fprint(w, `{"data":[{"id":11,"name":"Guides"}]}`) //nolint:errcheck
				case http.MethodPost:
					var body json.RawMessage
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					assert.JSONEq(t, `{"name":"Guides","slug":"guides","public":0,"enhancedPrivacy":false}`, string(body))
					fmt.Fprint(w, `{"data":{"id":11,"name":"Guides"}}`) //nolint:errcheck
				default:
					t.Errorf("unexpected method %s", r.Method)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			books, _, err := tt.list(client.Repos, &ListReposOptions{
				Offset: new(0), Limit: new(5), Type: RepositoryTypeBook, FilterByAbility: "create_doc",
			})
			require.NoError(t, err)
			require.Len(t, books.Items, 1)
			_, _, err = tt.create(client.Repos, CreateRepoRequest{Name: "Guides"})
			require.ErrorContains(t, err, "slug")
			book, _, err := tt.create(client.Repos, CreateRepoRequest{
				Name: "Guides", Slug: "guides", Public: new(AccessTypePrivate), EnhancedPrivacy: new(false),
			})
			require.NoError(t, err)
			assert.Equal(t, books.Items[0].ID, book.ID)
		})
	}
}

func TestRepoService_RepositoryRoutes(t *testing.T) {
	tests := []struct {
		name string
		id   RepoRef
		path string
	}{
		{"numeric ID", RepoByID(11), "/repos/11"},
		{"namespace", RepoBySlug("team", "guides"), "/repos/team/guides"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.path, r.URL.Path)
				switch r.Method {
				case http.MethodGet:
					fmt.Fprint(w, `{"data":{"id":11,"toc_yml":"toc"}}`) //nolint:errcheck
				case http.MethodPut:
					var body json.RawMessage
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					assert.JSONEq(t, `{"public":0,"toc":"- [Guide](guide)"}`, string(body))
					fmt.Fprint(w, `{"data":{"id":11}}`) //nolint:errcheck
				case http.MethodDelete:
					fmt.Fprint(w, `{"data":{"id":11}}`) //nolint:errcheck
				default:
					t.Errorf("unexpected method %s", r.Method)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			book, _, err := client.Repos.Get(ctx, tt.id)
			require.NoError(t, err)
			assert.Equal(t, "toc", book.TocYML)

			book, _, err = client.Repos.Update(ctx, tt.id,
				&UpdateRepoRequest{Public: new(AccessTypePrivate), TOC: new("- [Guide](guide)")})
			require.NoError(t, err)
			assert.Equal(t, int64(11), book.ID)

			book, _, err = client.Repos.Delete(ctx, tt.id)
			require.NoError(t, err)
			assert.Equal(t, int64(11), book.ID)
		})
	}
}
