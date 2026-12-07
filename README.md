# 🚀 Go-Yuque-SDK

![Supported Go Versions](https://img.shields.io/badge/Go-%3E%3D1.26-blue)
[![Package Version](https://badgen.net/github/release/flc1125/go-yuque/stable)](https://github.com/flc1125/go-yuque/releases)
[![GoDoc](https://pkg.go.dev/badge/github.com/flc1125/go-yuque)](https://pkg.go.dev/github.com/flc1125/go-yuque)
[![codecov](https://codecov.io/gh/flc1125/go-yuque/graph/badge.svg?token=Q9swL8mlGG)](https://codecov.io/gh/flc1125/go-yuque)
[![lint](https://github.com/flc1125/go-yuque/actions/workflows/lint.yml/badge.svg)](https://github.com/flc1125/go-yuque/actions/workflows/lint.yml)
[![tests](https://github.com/flc1125/go-yuque/actions/workflows/test.yml/badge.svg)](https://github.com/flc1125/go-yuque/actions/workflows/test.yml)
[![MIT license](https://img.shields.io/badge/license-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)

The Go-Yuque-SDK is a Go client library for accessing the [Yuque API](https://www.yuque.com/).

> [!WARNING]  
> 
> This is currently still a non-stable version, is not recommended for production use.

If you encounter any issues, you are welcome to [submit an issue](https://github.com/flc1125/go-yuque/issues/new).

## 📥 Installation

```bash
go get github.com/flc1125/go-yuque
```

## ✨ Features

See [features.md](features.md) for the supported operations.

The SDK covers the 38 operations in the July 22, 2026 OpenAPI 2.0.1 specification and the seven note and board operations in the [official CLI specification](https://github.com/yuque/yuque-open-cli/blob/main/spec/yuque-openapi.yaml).

## Usage

```go
client, err := yuque.NewClient(token)
if err != nil {
    return err
}

repo := yuque.RepoBySlug("team", "handbook")
page, _, err := client.Docs.List(ctx, repo, &yuque.ListDocsOptions{Limit: new(20)})
if err != nil {
    return err
}
for _, doc := range page.Items {
    fmt.Println(doc.ID, doc.Title)
}
```

For Yuque spaces, pass the full API base URL, such as
`yuque.WithBaseURL("https://your-space.yuque.com/api/v2/")`.
Use `RepoByID`, `DocByID` and `AccountByID` for numeric identifiers,
or use `RepoBySlug`, `DocBySlug` and `AccountByLogin` for paths and logins.

Service calls return the result, HTTP status and headers, and an error.
Use `errors.As(err, &apiErr)` with a `*yuque.APIError` to inspect the HTTP
status, Yuque code and message. `errors.Is(err, yuque.ErrInvalidResponse)`
identifies successful HTTP responses that did not match the expected contract.

The default timeout is 30 seconds, including retries. Use `WithTimeout`
and `WithRetryPolicy` to configure it. If your HTTP transport handles retries,
pass `yuque.WithRetryPolicy(yuque.RetryPolicy{})`. The SDK retries read methods,
follows same-origin redirects for reads, and treats write redirects as errors.

## Migrating to v0.5

| Previous API | New API |
| --- | --- |
| `UserService.Hello`, `UserService.GetUser` | `Users.Ping`, `Users.Me` |
| `DocService.GetDocs`, `DocService.GetDoc` | `Docs.List`, `Docs.Get` |
| `DocService.GetDocWithQuery`, `DocService.GetDocByID` | `Docs.Get` with `GetDocOptions`, `Docs.GetByID` with an `int64` |
| `DocService.GetTOCs`, `DocService.UpdateTOCs` | `Repos.GetTOC`, `Repos.UpdateTOC` |
| `RepoService`, `GroupService` | `Repos`, `Groups` |
| `SearchService.Search`, `StatisticService` | `Search`, `Statistics` |
| `NoteService`, `BoardService` | `Notes`, `Boards` |
| `Doc.Book`, `Doc`, `Book`, `BookType` | `Document.Repository`, `Document`, `Repository`, `RepositoryType` |
| `WithToken` | Pass the token to `NewClient` |
| `NewRetryableHTTPClient` and its options | `WithRetryPolicy` and `WithHTTPClient` |
| `WithRequestBasicAuth` | Use a custom HTTP transport for servers that need additional authentication |
| `ErrorResponse` and `IsErrorResponse` | `APIError` and `errors.As` |
| `Response.Response` | Read `StatusCode`, `Header` and `Meta` directly from the SDK response |
| `Client.NewRequest`, `Client.Do` | Use the resource methods or an ordinary `http.Client` for endpoints outside the SDK |

List methods expose `Items` and optional page metadata. For example, a nil
`Total` means the endpoint omitted the count. Notes expose pinned items in
`Pinned`. Resource IDs and statistic counts now use `int64` fields.
The SDK accepts quoted numbers in statistics and decodes them into numeric fields.
For note creation, inspect the returned error to detect a failed operation.
Use value requests for document, repository and note creation. Update requests
continue to use pointers for fields where omission differs from an empty or zero value.

The [contract fixture](internal/testdata/openapi-contract.json) records the
specification sources and the method, route and request fields checked by
`go test ./...`.

## 📜 License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
