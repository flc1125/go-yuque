<p align="center">
  <img src="internal/arts/logo.png" alt="go-yuque logo" width="400">
</p>

<h1 align="center">Youdu SDK for Go</h1>

<p align="center">
  <a href="#install"><img src="https://img.shields.io/badge/Go-%3E%3D1.26.0-blue" alt="Go 1.26.0 or later"></a>
  <a href="https://pkg.go.dev/github.com/flc1125/go-yuque"><img src="https://pkg.go.dev/badge/github.com/flc1125/go-yuque.svg" alt="Go Reference"></a>
  <a href="https://github.com/flc1125/go-yuque/releases/latest"><img src="https://img.shields.io/github/v/release/flc1125/go-yuque" alt="Latest release"></a>
  <a href="https://github.com/flc1125/go-yuque/actions/workflows/test.yml"><img src="https://github.com/flc1125/go-yuque/actions/workflows/test.yml/badge.svg" alt="Go test workflow"></a>
  <a href="https://github.com/flc1125/go-yuque/actions/workflows/lint.yml"><img src="https://github.com/flc1125/go-yuque/actions/workflows/lint.yml/badge.svg" alt="Go lint workflow"></a>
  <a href="https://app.codecov.io/gh/flc1125/go-yuque"><img src="https://codecov.io/gh/flc1125/go-yuque/branch/main/graph/badge.svg" alt="Codecov"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT"></a>
</p>

<a name="install"></a>

## 📦 Install

Requires Go 1.26 or later.

```sh
go get github.com/flc1125/go-yuque
```

## 🚀 Quick start

Replace `your-token` with a Yuque API token. This example prints the authenticated account's login.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/flc1125/go-yuque"
)

func main() {
	client, err := yuque.NewClient("your-token")
	if err != nil {
		log.Fatal(err)
	}

	user, _, err := client.Users.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.Login)
}
```

For a Yuque space, pass `yuque.WithBaseURL("https://your-space.yuque.com/api/v2/")` to `NewClient`.

## 📚 API coverage

| Client entry | Operations |
| --- | --- |
| `Docs` and `Repos` | Read, write, and delete documents and repositories. Read document versions and manage repository tables of contents. |
| `Users` and `Groups` | Check a token, read the current account, list teams and members, and manage memberships. |
| `Search` and `Statistics` | Search documents and repositories. Read team, member, repository, and document statistics. |
| `Notes` and `Boards` | List, read, create, and update short notes. Read, create, and update structured boards. |

Find method signatures and request options in the [package documentation](https://pkg.go.dev/github.com/flc1125/go-yuque).

## ⚙️ Client behavior

- **Resource references.** Use `RepoByID`, `DocByID`, and `AccountByID` with numeric IDs, or `RepoBySlug`, `DocBySlug`, and `AccountByLogin` with slugs and logins.
- **Pagination.** Paginated results expose `Items` and optional metadata. For example, a nil `Total` means Yuque omitted the count. Note lists also expose pinned entries in `Pinned`.
- **Errors.** Service calls return the result, response metadata, and an error. Read HTTP status and headers from `Response` when available. Use `errors.As` with `*yuque.APIError` for HTTP or API failures and `errors.Is(err, yuque.ErrInvalidResponse)` for response contract errors.
- **Timeouts and retries.** The default timeout is 30 seconds, including retries. Read requests may be retried and can follow same-origin redirects. Write redirects return an error. Configure these behaviors with `WithTimeout`, `WithRetryPolicy`, and `WithHTTPClient`. If your transport already handles retries, pass `WithRetryPolicy(yuque.RetryPolicy{})`.
- **Testing with mocks.** Client fields such as `Docs` and `Groups` expose interfaces. Depend on the interface in application code or assign a test implementation to the corresponding field.

## 🛠️ Development

```sh
go test -race ./...
make lint
```

The [contract fixture](internal/testdata/openapi-contract.json) pins the specification sources for the tests covering all 45 routes. Developer tools use a separate Go module in [internal/tools](internal/tools/go.mod).

## ⚖️ License

[MIT](LICENSE)
