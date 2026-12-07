package yuque

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// Ptr returns a pointer to a copy of v.
//
// Deprecated: Use new(v) with Go 1.26 or later.
//
//go:fix inline
func Ptr[T any](v T) *T {
	return new(v)
}

// RepoRef identifies a repository by ID or by owner and slug.
type RepoRef struct {
	id    int64
	owner string
	slug  string
}

// RepoByID identifies a repository by its numeric ID.
func RepoByID(id int64) RepoRef {
	return RepoRef{id: id}
}

// RepoBySlug identifies a repository by its owner login and slug.
func RepoBySlug(owner, slug string) RepoRef {
	return RepoRef{owner: owner, slug: slug}
}

func (r RepoRef) path() (string, error) {
	if r.owner == "" && r.slug == "" {
		segment, err := numericSegment(r.id)
		if err != nil {
			return "", err
		}
		return "repos/" + segment, nil
	}
	owner, err := pathSegment(r.owner)
	if err != nil {
		return "", err
	}
	slug, err := pathSegment(r.slug)
	if err != nil {
		return "", err
	}
	return "repos/" + owner + "/" + slug, nil
}

// DocRef identifies a document within a repository.
type DocRef struct {
	id   int64
	slug string
}

// DocByID identifies a document by its numeric ID.
func DocByID(id int64) DocRef {
	return DocRef{id: id}
}

// DocBySlug identifies a document by its slug within a repository.
func DocBySlug(slug string) DocRef {
	return DocRef{slug: slug}
}

func (d DocRef) segment() (string, error) {
	if d.slug != "" {
		return pathSegment(d.slug)
	}
	return numericSegment(d.id)
}

// AccountRef identifies a user or team by ID or login.
type AccountRef struct {
	id    int64
	login string
}

// AccountByID identifies a user or team by its numeric ID.
func AccountByID(id int64) AccountRef {
	return AccountRef{id: id}
}

// AccountByLogin identifies a user or team by its login.
func AccountByLogin(login string) AccountRef {
	return AccountRef{login: login}
}

func (a AccountRef) segment() (string, error) {
	if a.login != "" {
		return pathSegment(a.login)
	}
	return numericSegment(a.id)
}

func numericSegment(id int64) (string, error) {
	if id <= 0 {
		return "", errors.New("resource ID must be positive")
	}
	return strconv.FormatInt(id, 10), nil
}

func pathSegment(value string) (string, error) {
	if strings.TrimSpace(value) == "" || value == "." || value == ".." || strings.Contains(value, "/") {
		return "", errors.New("expected a single non-empty path segment")
	}
	return url.PathEscape(value), nil
}
