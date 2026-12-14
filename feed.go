package feed

// Version is the version of this module.
const Version = "0.1.0"

// Format selects the syndication wire format for [Feed.Render].
type Format string

const (
	// FormatRSS renders RSS 2.0 XML.
	FormatRSS Format = "rss"
	// FormatAtom renders Atom 1.0 (RFC 4287) XML.
	FormatAtom Format = "atom"
	// FormatJSON renders JSON Feed 1.1.
	FormatJSON Format = "json"
)

// ContentType returns the media type and UTF-8 charset for a rendered document,
// or an empty string for an unknown format.
func (f Format) ContentType() string {
	switch f {
	case FormatRSS:
		return "application/rss+xml; charset=utf-8"
	case FormatAtom:
		return "application/atom+xml; charset=utf-8"
	case FormatJSON:
		return "application/feed+json; charset=utf-8"
	default:
		return ""
	}
}
