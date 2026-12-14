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
