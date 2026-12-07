package yuque

import (
	"context"
	"net/http"
)

// Page holds one page of results. A nil metadata field indicates that the API
// did not supply that value.
type Page[T any] struct {
	Items   []T
	Total   *int
	Number  *int
	Size    *int
	HasMore *bool
}

func pageOf[T any](items []T, response *Response) *Page[T] {
	page := &Page[T]{Items: items}
	if response.Meta != nil {
		page.Total = response.Meta.Total
		page.Number = response.Meta.PageNo
		page.Size = response.Meta.PageSize
	}
	return page
}

// listPage decodes an endpoint whose data is an array.
func listPage[T any](ctx context.Context, client *Client, path string, request any, opts []RequestOption) (*Page[T], *Response, error) {
	items, response, err := execute[[]T](ctx, client, http.MethodGet, path, request, opts)
	if err != nil {
		return nil, response, err
	}
	return pageOf(items, response), response, nil
}
