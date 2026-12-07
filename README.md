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

docs, resp, err := client.DocService.GetDocs(ctx, "team/handbook", &yuque.GetDocsRequest{
    Limit: new(20),
})
```

Use a space-specific endpoint for resources in a Yuque space.

```go
client, err := yuque.NewClient(token, yuque.WithBaseURL("https://your-space.yuque.com/api/v2/"))
```

Service calls return the decoded result, the HTTP response and an error. When Yuque returns an HTTP error, use the response to read the status and rate-limit headers. The default client retries reads and makes a single attempt for writes.

## 📜 License

The MIT License (MIT). Please see [License File](LICENSE) for more information.
