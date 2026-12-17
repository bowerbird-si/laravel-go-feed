# Getting started

Install the module, build one `Feed` with validated `Timestamp` values, and serve RSS 2.0, Atom 1.0, and JSON Feed 1.1 routes in Laravel for Go.

## Install

Use Go 1.27 or later with Laravel for Go v0.4.0.

```shellscript
go get github.com/bowerbird-si/laravel-go-feed
```

The root `feed` package uses only the Go standard library. Import `github.com/bowerbird-si/laravel-go-feed/laravelfeed` when you want `*web.Response` helpers for Laravel for Go routes.

## Render RSS 2.0, Atom 1.0, and JSON Feed 1.1

The [quick-start example](../example_test.go) creates one `Feed`, adds an `Item` with a UTC `Timestamp`, and renders all three formats with `f.Render(format)`.

| Format | `feed.Format` | `Content-Type` | Date format |
| --- | --- | --- | --- |
| RSS 2.0 | `feed.FormatRSS` | `application/rss+xml; charset=utf-8` | RFC 2822 |
| Atom 1.0 | `feed.FormatAtom` | `application/atom+xml; charset=utf-8` | RFC 3339 |
| JSON Feed 1.1 | `feed.FormatJSON` | `application/feed+json; charset=utf-8` | RFC 3339 |

## Serve feeds in Laravel for Go

See the [Laravel route example](../laravelfeed/example_test.go) for mounting `/feed.xml`, `/atom.xml`, and `/feed.json` from one shared feed. Call `laravelfeed.Response(f, format)` (or `RSSResponse`, `AtomResponse`, `JSONResponse`) to return `200 OK` with the matching `Content-Type`, `X-Content-Type-Options: nosniff`, and `Cache-Control: public, max-age=3600`.

Read the [cookbook](cookbook.md) for enclosures, HTML bodies, and custom cache control, or [troubleshooting](troubleshooting.md) for validation errors.
