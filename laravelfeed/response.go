package laravelfeed

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-feed"
)

// DefaultCacheControl is the Cache-Control header applied by [Response],
// [RSSResponse], [AtomResponse], and [JSONResponse].
const DefaultCacheControl = "public, max-age=3600"

// ErrInvalidCacheControl indicates the supplied Cache-Control header value is
// blank or contains bytes invalid in an HTTP header value.
var ErrInvalidCacheControl = errors.New("invalid Cache-Control header value")

// Response renders f in the requested format as a 200 OK [*web.Response] with
// [DefaultCacheControl], the format's Content-Type, and
// X-Content-Type-Options: nosniff.
func Response(f *feed.Feed, format feed.Format) (*web.Response, error) {
	return ResponseWithCacheControl(f, format, DefaultCacheControl)
}

// ResponseWithCacheControl renders f in the requested format as a 200 OK
// [*web.Response] with a custom Cache-Control header, the format's
// Content-Type, and X-Content-Type-Options: nosniff.
//
// CacheControl is checked for non-blank ASCII HTTP field-value syntax (no CR,
// LF, control bytes, or non-ASCII bytes); the caller supplies valid directive
// semantics.
func ResponseWithCacheControl(f *feed.Feed, format feed.Format, cacheControl string) (*web.Response, error) {
	if !validHeaderValue(cacheControl) {
		return nil, ErrInvalidCacheControl
	}
	body, err := f.Render(format)
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Content-Type", format.ContentType())
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Cache-Control", cacheControl)
	return &web.Response{
		Status: http.StatusOK,
		Header: header,
		Body:   []byte(body),
	}, nil
}

// RSSResponse renders f as an RSS 2.0 [*web.Response] with [DefaultCacheControl].
func RSSResponse(f *feed.Feed) (*web.Response, error) {
	return Response(f, feed.FormatRSS)
}

// AtomResponse renders f as an Atom 1.0 [*web.Response] with [DefaultCacheControl].
func AtomResponse(f *feed.Feed) (*web.Response, error) {
	return Response(f, feed.FormatAtom)
}

// JSONResponse renders f as a JSON Feed 1.1 [*web.Response] with [DefaultCacheControl].
func JSONResponse(f *feed.Feed) (*web.Response, error) {
	return Response(f, feed.FormatJSON)
}

func validHeaderValue(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		b := value[i]
		if b != '\t' && (b < 0x20 || b > 0x7E) {
			return false
		}
	}
	return true
}
