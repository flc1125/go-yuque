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
		list   func(*repoService, *GetReposRequest) ([]*Book, *Response, error)
		create func(*repoService, *CreateRepoRequest) (*Book, *Response, error)
	}{
		{
			name: "personal", path: "/users/17/repos",
			list: func(s *repoService, query *GetReposRequest) ([]*Book, *Response, error) {
				return s.GetUserRepos(ctx, int64(17), query)
			},
			create: func(s *repoService, input *CreateRepoRequest) (*Book, *Response, error) {
				return s.CreateUserRepo(ctx, int64(17), input)
			},
		},
		{
			name: "team", path: "/groups/team/repos",
			list: func(s *repoService, query *GetReposRequest) ([]*Book, *Response, error) {
				return s.GetGroupRepos(ctx, "team", query)
			},
			create: func(s *repoService, input *CreateRepoRequest) (*Book, *Response, error) {
				return s.CreateGroupRepo(ctx, "team", input)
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
			books, _, err := tt.list(client.RepoService, &GetReposRequest{
				Offset: new(0), Limit: new(5), Type: BookTypeBook, FilterByAbility: "create_doc",
			})
			require.NoError(t, err)
			require.Len(t, books, 1)
			_, _, err = tt.create(client.RepoService, &CreateRepoRequest{Name: "Guides"})
			require.ErrorContains(t, err, "slug")
			book, _, err := tt.create(client.RepoService, &CreateRepoRequest{
				Name: "Guides", Slug: "guides", Public: new(AccessTypePrivate), EnhancedPrivacy: new(false),
			})
			require.NoError(t, err)
			assert.Equal(t, books[0].ID, book.ID)
		})
	}
}

func TestRepoService_RepositoryRoutes(t *testing.T) {
	tests := []struct {
		name string
		id   any
		path string
	}{
		{"numeric ID", int64(11), "/repos/11"},
		{"namespace", "team/guides", "/repos/team/guides"},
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
			book, _, err := client.RepoService.GetRepo(ctx, tt.id)
			require.NoError(t, err)
			assert.Equal(t, "toc", book.TocYML)

			book, _, err = client.RepoService.UpdateRepo(ctx, tt.id,
				&UpdateRepoRequest{Public: new(AccessTypePrivate), TOC: new("- [Guide](guide)")})
			require.NoError(t, err)
			assert.Equal(t, 11, book.ID)

			book, _, err = client.RepoService.DeleteRepo(ctx, tt.id)
			require.NoError(t, err)
			assert.Equal(t, 11, book.ID)
		})
	}
}
