package yuque

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Ptr is a helper function to get the pointer of a value.
//
// Deprecated: Use new(v) instead. Go 1.26 allows new to take an expression.
//
//go:fix inline
func Ptr[T any](v T) *T {
	return new(v)
}

// parseID is a helper function to parse the id.
func parseID(id any) (string, error) {
	switch v := id.(type) {
	case string:
		return v, nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(v), nil
	}
	return "", fmt.Errorf("invalid id type: %T", id)
}

func pathID(id any) (string, error) {
	value, err := parseID(id)
	if err != nil {
		return "", err
	}
	if value == "" || value == "." || value == ".." || strings.Contains(value, "/") {
		return "", errors.New("expected a single non-empty path segment")
	}
	return url.PathEscape(value), nil
}

// repoPath accepts a numeric ID or a namespace in the form owner/slug.
func repoPath(bookID any) (string, error) {
	value, err := parseID(bookID)
	if err != nil {
		return "", err
	}
	owner, slug, namespaced := strings.Cut(value, "/")
	first, err := pathID(owner)
	if err != nil {
		return "", err
	}
	if !namespaced {
		return "repos/" + first, nil
	}

	second, err := pathID(slug)
	if err != nil {
		return "", err
	}
	return "repos/" + first + "/" + second, nil
}
