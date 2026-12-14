package laravelfeed_test

import (
	"testing"

	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-feed"
	"github.com/bowerbird-si/laravel-go-feed/laravelfeed"
)

func serveShortLived(f *feed.Feed) (*web.Response, error) {
	return laravelfeed.ResponseWithCacheControl(f, feed.FormatAtom, "public, max-age=300")
}

func TestCookbookServeShortLived(t *testing.T) {
	res, err := serveShortLived(sampleFeed(t))
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q, want public, max-age=300", got)
	}
	if got := res.Header.Get("Content-Type"); got != "application/atom+xml; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}
