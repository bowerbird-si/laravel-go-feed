package laravelfeed_test

import (
	"fmt"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-feed"
	"github.com/bowerbird-si/laravel-go-feed/laravelfeed"
)

func ExampleResponse() {
	published, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		panic(err)
	}
	base := feed.New("News", "https://example.com", "Updates from the site.").
		WithAuthor(feed.NewAuthor("Editorial team")).
		AddItem(
			feed.NewItem("tag:example.com,2026:first", "First update", "https://example.com/first").
				WithContentText("Welcome to our news feed.").
				WithPublished(published),
		)

	res, err := laravelfeed.RSSResponse(base.Clone().WithSelfURL("https://example.com/feed.xml"))
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Status, res.Header.Get("Content-Type"), res.Header.Get("Cache-Control"))
	// Output:
	// 200 application/rss+xml; charset=utf-8 public, max-age=3600
}

// Compile-checked example showing how to mount RSS, Atom, and JSON Feed routes
// in a Laravel for Go application.
func Example_routes() {
	published, _ := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	base := feed.New("News", "https://example.com", "Updates from the site.").
		WithAuthor(feed.NewAuthor("Editorial team")).
		AddItem(
			feed.NewItem("tag:example.com,2026:first", "First update", "https://example.com/first").
				WithContentText("Welcome to our news feed.").
				WithPublished(published),
		)

	_, _ = laravel.New(laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				routes := []struct {
					path   string
					format feed.Format
				}{
					{"/feed.xml", feed.FormatRSS},
					{"/atom.xml", feed.FormatAtom},
					{"/feed.json", feed.FormatJSON},
				}
				for _, entry := range routes {
					perFormat := base.Clone().WithSelfURL("https://example.com" + entry.path)
					format := entry.format
					route.Get(entry.path, func(*web.Request) *web.Response {
						res, err := laravelfeed.Response(perFormat, format)
						if err != nil {
							return web.Text("feed error").WithStatus(http.StatusInternalServerError)
						}
						return res
					})
				}
			},
		},
	})
}
