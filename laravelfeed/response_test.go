package laravelfeed_test

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-feed"
	"github.com/bowerbird-si/laravel-go-feed/laravelfeed"
)

func sampleFeed(t *testing.T) *feed.Feed {
	t.Helper()
	epoch, err := feed.TimestampFromUnix(0)
	if err != nil {
		t.Fatal(err)
	}
	return feed.New("News", "https://example.com", "Updates from the site.").
		WithAuthor(feed.NewAuthor("Editorial team")).
		AddItem(
			feed.NewItem("tag:example.com,2026:first", "First post", "https://example.com/first").
				WithPublished(epoch).
				WithContentText("First update"),
		)
}

func TestRouterServesAllFormatsWithExactHeadersAndBodies(t *testing.T) {
	model := sampleFeed(t)
	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Get("/feed.xml", func(*web.Request) *web.Response {
					res, err := laravelfeed.RSSResponse(model)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/atom.xml", func(*web.Request) *web.Response {
					res, err := laravelfeed.AtomResponse(model)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/feed.json", func(*web.Request) *web.Response {
					res, err := laravelfeed.JSONResponse(model)
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
				route.Get("/uncached.json", func(*web.Request) *web.Response {
					res, err := laravelfeed.ResponseWithCacheControl(model, feed.FormatJSON, "private, no-store")
					if err != nil {
						return web.Fail(err)
					}
					return res
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"APP_ENV": "testing",
		"APP_URL": "https://example.com",
	}))

	cases := []struct {
		path         string
		format       feed.Format
		contentType  string
		cacheControl string
	}{
		{"/feed.xml", feed.FormatRSS, "application/rss+xml; charset=utf-8", "public, max-age=3600"},
		{"/atom.xml", feed.FormatAtom, "application/atom+xml; charset=utf-8", "public, max-age=3600"},
		{"/feed.json", feed.FormatJSON, "application/feed+json; charset=utf-8", "public, max-age=3600"},
		{"/uncached.json", feed.FormatJSON, "application/feed+json; charset=utf-8", "private, no-store"},
	}

	for _, tc := range cases {
		resp := client.Get(tc.path)
		resp.AssertOK()
		headers := resp.Header
		if vals := headers.Values("Content-Type"); len(vals) != 1 || vals[0] != tc.contentType {
			t.Fatalf("%s: Content-Type = %v, want [%q]", tc.path, vals, tc.contentType)
		}
		if got := headers.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s: X-Content-Type-Options = %q, want nosniff", tc.path, got)
		}
		if got := headers.Get("Cache-Control"); got != tc.cacheControl {
			t.Fatalf("%s: Cache-Control = %q, want %q", tc.path, got, tc.cacheControl)
		}

		wantBody, err := model.Render(tc.format)
		if err != nil {
			t.Fatal(err)
		}
		gotBody := resp.Body
		if gotBody != wantBody {
			t.Fatalf("%s: body mismatch", tc.path)
		}

		if strings.HasSuffix(tc.path, ".json") {
			var doc map[string]any
			if err := json.Unmarshal([]byte(gotBody), &doc); err != nil {
				t.Fatalf("%s: invalid JSON: %v", tc.path, err)
			}
			if doc["version"] != "https://jsonfeed.org/version/1.1" {
				t.Fatalf("%s: unexpected version %v", tc.path, doc["version"])
			}
		} else {
			var v any
			if err := xml.Unmarshal([]byte(gotBody), &v); err != nil {
				t.Fatalf("%s: invalid XML: %v", tc.path, err)
			}
		}
	}

	client.Get("/missing").AssertStatus(http.StatusNotFound)
}

func TestResponseRejectsBadHeadersAndPropagatesRenderErrors(t *testing.T) {
	model := sampleFeed(t)
	for _, header := range []string{
		"",
		" \t ",
		"no-store\r\nx-injected: yes",
		"no-store\n",
		"no-store\x00",
		"no-store\x7f",
		"no-store\u00e9",
	} {
		if _, err := laravelfeed.ResponseWithCacheControl(model, feed.FormatRSS, header); !errors.Is(err, laravelfeed.ErrInvalidCacheControl) {
			t.Fatalf("header %q: got %v, want ErrInvalidCacheControl", header, err)
		}
	}

	model.Description = ""
	_, err := laravelfeed.RSSResponse(model)
	if !errors.Is(err, feed.ErrMissingField) {
		t.Fatalf("got %v, want ErrMissingField", err)
	}
}
