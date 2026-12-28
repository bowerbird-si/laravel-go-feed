# laravel-go-feed

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-feed/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-feed/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-feed) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-feed/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

RSS 2.0, Atom 1.0, and JSON Feed 1.1 builder and HTTP responses for Laravel for Go. Build one typed feed and render validated XML or JSON responses for every syndication format.

The root `feed` package uses only the Go standard library and builds on 32-bit `GOARCH=386`. The `laravelfeed` subpackage returns Laravel for Go v0.7.0 `*web.Response` values.

## Quick start

```shellscript
go get github.com/bowerbird-si/laravel-go-feed
```

```go
package feed_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/laravel-go-feed"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	published, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		panic(err)
	}
	entry := feed.NewItem(
		"https://example.com/updates/first",
		"First update",
		"https://example.com/updates/first",
	).
		WithSummary("The first news update.").
		WithContentText("Welcome to our news feed.").
		WithPublished(published)

	f := feed.New("News", "https://example.com", "Updates from the site.").
		WithAuthor(feed.NewAuthor("Editorial team")).
		AddItem(entry)

	for _, format := range []feed.Format{feed.FormatRSS, feed.FormatAtom, feed.FormatJSON} {
		body, err := f.Render(format)
		if err != nil {
			panic(err)
		}
		fmt.Println(format.ContentType(), strings.Contains(body, "First update"))
	}
	// Output:
	// application/rss+xml; charset=utf-8 true
	// application/atom+xml; charset=utf-8 true
	// application/feed+json; charset=utf-8 true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it. See [`laravelfeed/example_test.go`](laravelfeed/example_test.go) for mounting `/feed.xml`, `/atom.xml`, and `/feed.json` routes in Laravel for Go.

## Installation and configuration

Import `github.com/bowerbird-si/laravel-go-feed` for standalone feed rendering, or add `github.com/bowerbird-si/laravel-go-feed/laravelfeed` for `Response`, `ResponseWithCacheControl`, `RSSResponse`, `AtomResponse`, and `JSONResponse`.

Read [Getting started](docs/getting-started.md), the [cookbook](docs/cookbook.md), [troubleshooting](docs/troubleshooting.md), and [differences from the Rust package](docs/differences-from-rust.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-feed` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
21 tests (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-feed`](https://github.com/bowerbird-si/laravel-rust-feed): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Implements [RSS 2.0](https://www.rssboard.org/rss-specification), [Atom 1.0 (RFC 4287)](https://www.rfc-editor.org/rfc/rfc4287.html), and [JSON Feed 1.1](https://www.jsonfeed.org/version/1.1/) for [Laravel for Go](https://github.com/laravel/go-framework).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
