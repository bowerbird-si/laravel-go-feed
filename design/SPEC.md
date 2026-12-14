# Syndication feeds (RSS 2.0, Atom 1.0, JSON Feed 1.1)

This original Go package builds and renders RSS 2.0, Atom 1.0 (RFC 4287), and JSON Feed 1.1 documents from a single typed model and returns HTTP responses in Laravel for Go v0.3.0. It mirrors `bowerbird-si/laravel-rust-feed` v0.1.0 in idiomatic Go.

## Model and rendering contract

- Root package `feed` (`github.com/bowerbird-si/laravel-go-feed`) uses only the Go standard library and builds on 32-bit targets (`GOARCH=386`).
- `Feed`, `Item`, `Author`, `Enclosure`, and `Timestamp` represent feed metadata, entries, authors, attachments, and validated UTC timestamps (`1970-9999`, second precision).
- `Format` (`FormatRSS`, `FormatAtom`, `FormatJSON`) selects the wire format and `Content-Type` (`application/rss+xml; charset=utf-8`, `application/atom+xml; charset=utf-8`, `application/feed+json; charset=utf-8`).
- `(*Feed).Render`, `RenderRSS`, `RenderAtom`, and `RenderJSON` validate required fields, `http(s)` URLs, RFC 9110 MIME types, RFC 5646 BCP 47 language tags, basic ASCII email addresses, Atom absolute IRI identifiers, XML-safe RSS GUIDs, JSON Feed unique item IDs, and XML escaping with illegal control-character and invalid-UTF-8 stripping before emitting output.
- RSS 2.0 uses RFC 2822 timestamps (`pubDate`, `lastBuildDate`), HTML-escapes plain-text summaries/fallbacks inside `<description>` before XML serialization, emits `<atom:link rel="self">` when `SelfURL` is set, emits `<author>` for the first author with email and `<dc:creator>` for others, emits `<content:encoded>` for HTML content, and emits the first enclosure for validator compatibility.
- Atom 1.0 uses RFC 3339 timestamps, resolves feed `<id>` from explicit `ID`, `SelfURL`, or `Link`, requires an update/publication timestamp on every entry and feed, requires a feed author or entry-level authors on every entry, permits repeated entry IDs for revisions per RFC 4287 §4.1.1, and prefers HTML when both HTML and text content are present.
- JSON Feed 1.1 emits `https://jsonfeed.org/version/1.1`, RFC 3339 dates, all attachments with `uint64` byte sizes, rejects duplicate item IDs, disables HTML-escaping of `<`, `>`, `&` inside JSON strings, and falls back to `Summary` or `""` for `content_text` when both content fields are omitted.

## Laravel integration

Subpackage `laravelfeed` (`github.com/bowerbird-si/laravel-go-feed/laravelfeed`) integrates with `go.laravel.com` v0.3.0:

- `Response`, `ResponseWithCacheControl`, `RSSResponse`, `AtomResponse`, and `JSONResponse` return `(*web.Response, error)` with `200 OK`, the format's `Content-Type`, `X-Content-Type-Options: nosniff`, and `Cache-Control: public, max-age=3600` (`DefaultCacheControl`) by default.

## Scope

The package generates syndication documents and HTTP responses in memory. Querying items from a database, ETag or CDN caching, and feed discovery `<link>` tags in HTML templates belong in the application layer.
