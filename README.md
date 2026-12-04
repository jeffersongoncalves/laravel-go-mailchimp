![Laravel Go Mailchimp](banners/laravel-go-mailchimp.png)

# Laravel Go Mailchimp

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-mailchimp?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mailchimp/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-mailchimp/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mailchimp/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-mailchimp?style=flat-square)](LICENSE.md)

[Mailchimp](https://mailchimp.com) Marketing API v3 client for [Laravel for Go](https://laravel.com/go). It covers:

- audiences (lists)
- members
- campaigns
- reports
- automations

The datacenter comes from the API key suffix. The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-mailchimp](https://github.com/jeffersongoncalves/laravel-mailchimp).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-mailchimp
```

```go
import mailchimp "github.com/jeffersongoncalves/laravel-go-mailchimp"

laravel.Options{
	Packages: []laravel.Package{mailchimp.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `MAILCHIMP_API_KEY` | none, e.g. `abc123-us21` (`us21` is the datacenter) |
| `MAILCHIMP_BASE_URL` | `https://<dc>.api.mailchimp.com/3.0` |

## Usage

```go
func subscribe(r *web.Request) *web.Response {
	mc := mailchimp.From(r)

	mc.Members().Add(r, "list-id", "ada@example.com", mailchimp.Member{FirstName: "Ada", Tags: []string{"beta"}})
	mc.Members().Update(r, "list-id", mailchimp.SubscriberHash("ada@example.com"), mailchimp.Member{Status: "unsubscribed"})

	mc.Campaigns().Create(r, "list-id", "regular", mailchimp.Object{"subject_line": "Hello", "from_name": "Acme"})
	mc.Campaigns().List(r, mailchimp.Page{Count: 10}, "sent", "")
	// ...
}
```

Also available:

- `Lists().List` / `Get`
- `Members().List`
- `Campaigns().Get` / `Send`
- `Reports().Get`
- `Automations().List`
- `Get`, `Post` and `Patch` for any other endpoint

## Defaults and empty fields

- `Members().Add` subscribes by default.
- Empty `Member` fields, `Page` values and filters are left out of the request.

## Errors

Every call returns the decoded JSON (`any`). The PHP package returns `null` on failure. Here you get an error instead:

- `*mailchimp.APIError{Status, Message, Body}` for a non-2xx answer. `Message` is Mailchimp's `detail`, else its `title`.
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
