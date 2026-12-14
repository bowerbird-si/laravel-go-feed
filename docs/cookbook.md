# Cookbook

Attach podcast or media enclosures, include HTML content and categories, customize HTTP `Cache-Control` headers, and render feeds without Laravel.

## Add HTML content, categories, and enclosures

Attach `feed.Enclosure` media files, tags, and HTML bodies to a `feed.Item`. In RSS 2.0, HTML is emitted in `<content:encoded>` and the first enclosure is emitted as `<enclosure>` for validator compatibility; Atom and JSON Feed emit all enclosures and attachments.

```go
package feed_test

import "github.com/bowerbird-si/laravel-go-feed"

func buildPodcastFeed() (*feed.Feed, error) {
	published, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		return nil, err
	}
	episode := feed.NewItem(
		"tag:example.com,2026:episode-1",
		"Episode 1: Launch",
		"https://example.com/episodes/1",
	).
		WithSummary("An overview of the release.").
		WithContentHTML("<p>Full episode notes.</p>").
		WithPublished(published).
		WithCategory("releases").
		WithEnclosure(feed.NewEnclosure(
			"https://example.com/media/episode-1.mp3",
			12_345_678,
			"audio/mpeg",
		))

	return feed.New("Podcast", "https://example.com", "Weekly audio updates.").
		WithSelfURL("https://example.com/feed.xml").
		WithAuthor(
			feed.NewAuthor("Editorial team").
				WithURL("https://example.com/team"),
		).
		AddItem(episode), nil
}
```

RSS 2.0 plain-text summaries and text fallbacks are HTML-escaped before XML serialization so literal angle brackets render as text. Atom prefers `ContentHTML` over `ContentText` when both are set.

## Customize HTTP cache headers

Use `laravelfeed.ResponseWithCacheControl` when a feed updates frequently or sits behind a CDN with a custom caching policy. Blank values or control characters fail with `laravelfeed.ErrInvalidCacheControl`.

```go
package laravelfeed_test

import (
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-feed"
	"github.com/bowerbird-si/laravel-go-feed/laravelfeed"
)

func serveShortLived(f *feed.Feed) (*web.Response, error) {
	return laravelfeed.ResponseWithCacheControl(f, feed.FormatAtom, "public, max-age=300")
}
```

## Convert standard `time.Time` values

Convert an existing Go `time.Time` into a validated UTC `feed.Timestamp` with `feed.TimestampFromTime`. Sub-second precision is truncated to whole seconds and years outside `1970-9999` UTC return `feed.ErrInvalidTimestamp`.

```go
ts, err := feed.TimestampFromTime(publishedAt)
if err != nil {
	return err
}
item := feed.NewItem("tag:example.com,2026:1", "Update", "https://example.com/1").
	WithPublished(ts)
```

## Use without Laravel for Go

Import only `github.com/bowerbird-si/laravel-go-feed` for static-site generators, CLI tools, or standard `net/http` handlers. The root package has no framework or third-party dependencies. Call `f.RenderRSS()`, `f.RenderAtom()`, or `f.RenderJSON()` directly to get the rendered UTF-8 string.
