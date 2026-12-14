package feed_test

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-feed"
)

const (
	nsAtom    = "http://www.w3.org/2005/Atom"
	nsContent = "http://purl.org/rss/1.0/modules/content/"
	nsDC      = "http://purl.org/dc/elements/1.1/"
	homeURL   = "https://example.com"
	entryURL  = "https://example.com/first?a=1&b=2"
	entryID   = "tag:example.com,2026:first"
	mediaURL  = "https://example.test/first.mp3?a=1&b=2"
	iconURL   = "https://example.com/icon.png"
	htmlBody  = "<p>A &amp; B 'quoted' \"twice\" ]]> 📰</p>"
	category  = "A & B < C > D \"quoted\" and 'quoted'\r\n\t"
)

type xmlNode struct {
	name  xml.Name
	attrs []xml.Attr
	text  string
	nodes []*xmlNode
}

func parseXML(t *testing.T, input string) *xmlNode {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(input))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("xml decode failed: %v\ninput:\n%s", err, input)
		}
		switch v := tok.(type) {
		case xml.StartElement:
			node := &xmlNode{name: v.Name, attrs: v.Attr}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.nodes = append(parent.nodes, node)
			} else {
				root = node
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(v)
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
	if root == nil {
		t.Fatalf("empty XML document")
	}
	return root
}

func (n *xmlNode) attr(space, local string) (string, bool) {
	for _, a := range n.attrs {
		if a.Name.Space == space && a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (n *xmlNode) child(t *testing.T, space, local string) *xmlNode {
	t.Helper()
	var matches []*xmlNode
	for _, c := range n.nodes {
		if c.name.Space == space && c.name.Local == local {
			matches = append(matches, c)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 <%s %s> child under <%s>, got %d", space, local, n.name.Local, len(matches))
	}
	return matches[0]
}

func (n *xmlNode) children(space, local string) []*xmlNode {
	var matches []*xmlNode
	for _, c := range n.nodes {
		if c.name.Space == space && c.name.Local == local {
			matches = append(matches, c)
		}
	}
	return matches
}

func sampleFeed(t *testing.T) *feed.Feed {
	t.Helper()
	published, err := feed.TimestampFromYMDHMS(2000, 2, 29, 1, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	author := feed.NewAuthor("News team").
		WithEmail(strings.Join([]string{"editor", "example.com"}, "@")).
		WithURL("https://example.com/about")
	item := feed.NewItem(entryID, "First & <update>\x00", entryURL).
		WithSummary("Summary\r\nNext line").
		WithContentHTML(htmlBody + "\x0b\ufffe").
		WithContentText("A plain update").
		WithPublished(published).
		WithUpdated(updated).
		WithAuthor(author).
		WithAuthor(feed.NewAuthor("Production team")).
		WithCategory(category).
		WithEnclosure(feed.NewEnclosure(mediaURL, 123, "audio/mpeg")).
		WithEnclosure(feed.NewEnclosure("https://example.test/first.ogg", 456, "audio/ogg"))

	return feed.New("News", homeURL, "Updates & announcements").
		WithLanguage("nl").
		WithIcon(iconURL).
		WithCopyright("Example publication").
		WithAuthor(feed.NewAuthor("Editorial team")).
		AddItem(item)
}

func assertFieldErr(t *testing.T, err error, wantSentinel error, wantField string) {
	t.Helper()
	if !errors.Is(err, wantSentinel) {
		t.Fatalf("got error %v, want sentinel %v", err, wantSentinel)
	}
	var fe *feed.FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("expected *feed.FieldError, got %T (%v)", err, err)
	}
	if fe.Field != wantField {
		t.Fatalf("got field %q, want %q", fe.Field, wantField)
	}
}

func TestGoldenMatchesRustTwin(t *testing.T) {
	t.Run("sample.rss.xml", func(t *testing.T) {
		got, err := sampleFeed(t).
			WithSelfURL("https://example.com/feed.xml?view=full&language=nl").
			RenderRSS()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "sample.rss.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("RSS golden mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("sample.atom.xml", func(t *testing.T) {
		got, err := sampleFeed(t).
			WithSelfURL("https://example.com/atom.xml?x=1&y=2").
			RenderAtom()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "sample.atom.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("Atom golden mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("sample.feed.json", func(t *testing.T) {
		f := sampleFeed(t).WithSelfURL("https://example.com/feed.json")
		f.Items[0].Enclosures[1].Length = math.MaxUint64
		got, err := f.RenderJSON()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "sample.feed.json"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("JSON Feed golden mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("minimal.rss.xml", func(t *testing.T) {
		got, err := feed.New("News", homeURL, "Site news").
			AddItem(
				feed.NewItem(entryURL, "First post", entryURL).
					WithGUIDIsPermalink(true).
					WithContentText("The whole entry"),
			).
			RenderRSS()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "minimal.rss.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("minimal RSS golden mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})

	t.Run("html_escaped_summary.rss.xml", func(t *testing.T) {
		got, err := feed.New("News", homeURL, "Site news").
			AddItem(feed.NewItem("item-1", "Post", entryURL).
				WithSummary(`Use <em>emphasis</em> & "quotes"`)).
			RenderRSS()
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata", "golden", "html_escaped_summary.rss.xml"))
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("html_escaped_summary RSS golden mismatch\ngot:\n%s\nwant:\n%s", got, string(want))
		}
	})
}

func TestRSSHasRequiredElementsNamespacesAndDates(t *testing.T) {
	selfURL := "https://example.com/feed.xml?view=full&language=nl"
	rss, err := sampleFeed(t).WithSelfURL(selfURL).Render(feed.FormatRSS)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rss, `<?xml version="1.0" encoding="UTF-8"?>`) {
		t.Fatalf("missing XML declaration")
	}

	root := parseXML(t, rss)
	if root.name.Local != "rss" {
		t.Fatalf("root tag = %q, want rss", root.name.Local)
	}
	if v, _ := root.attr("", "version"); v != "2.0" {
		t.Fatalf("version = %q, want 2.0", v)
	}
	if v, _ := root.attr("xmlns", "atom"); v != nsAtom {
		t.Fatalf("xmlns:atom = %q", v)
	}
	if v, _ := root.attr("xmlns", "dc"); v != nsDC {
		t.Fatalf("xmlns:dc = %q", v)
	}
	if v, _ := root.attr("xmlns", "content"); v != nsContent {
		t.Fatalf("xmlns:content = %q", v)
	}

	channel := root.child(t, "", "channel")
	for _, tc := range [][2]string{
		{"title", "News"},
		{"link", homeURL},
		{"description", "Updates & announcements"},
		{"lastBuildDate", "Mon, 14 Dec 2026 12:00:00 +0000"},
		{"language", "nl"},
		{"copyright", "Example publication"},
	} {
		if got := channel.child(t, "", tc[0]).text; got != tc[1] {
			t.Fatalf("channel.%s = %q, want %q", tc[0], got, tc[1])
		}
	}

	selfLink := channel.child(t, nsAtom, "link")
	if v, _ := selfLink.attr("", "rel"); v != "self" {
		t.Fatalf("selfLink rel = %q", v)
	}
	if v, _ := selfLink.attr("", "type"); v != "application/rss+xml" {
		t.Fatalf("selfLink type = %q", v)
	}
	if v, _ := selfLink.attr("", "href"); v != selfURL {
		t.Fatalf("selfLink href = %q", v)
	}

	image := channel.child(t, "", "image")
	if image.child(t, "", "url").text != iconURL ||
		image.child(t, "", "title").text != "News" ||
		image.child(t, "", "link").text != homeURL {
		t.Fatalf("unexpected image element: %+v", image)
	}

	entry := channel.child(t, "", "item")
	if entry.child(t, "", "title").text != "First & <update>" {
		t.Fatalf("item title = %q", entry.child(t, "", "title").text)
	}
	if entry.child(t, "", "link").text != entryURL {
		t.Fatalf("item link = %q", entry.child(t, "", "link").text)
	}
	if entry.child(t, "", "description").text != "Summary\r\nNext line" {
		t.Fatalf("item description = %q", entry.child(t, "", "description").text)
	}
	if entry.child(t, nsContent, "encoded").text != htmlBody {
		t.Fatalf("item content:encoded = %q", entry.child(t, nsContent, "encoded").text)
	}
	if entry.child(t, "", "category").text != category {
		t.Fatalf("item category = %q", entry.child(t, "", "category").text)
	}
	guid := entry.child(t, "", "guid")
	if v, _ := guid.attr("", "isPermaLink"); v != "false" {
		t.Fatalf("guid isPermaLink = %q", v)
	}
	if guid.text != entryID {
		t.Fatalf("guid = %q", guid.text)
	}
	if entry.child(t, "", "pubDate").text != "Tue, 29 Feb 2000 01:02:03 +0000" {
		t.Fatalf("pubDate = %q", entry.child(t, "", "pubDate").text)
	}
	wantAuthor := strings.Join([]string{"editor", "example.com (News team)"}, "@")
	if entry.child(t, "", "author").text != wantAuthor {
		t.Fatalf("author = %q, want %q", entry.child(t, "", "author").text, wantAuthor)
	}
	if entry.child(t, nsDC, "creator").text != "Production team" {
		t.Fatalf("dc:creator = %q", entry.child(t, nsDC, "creator").text)
	}
	enc := entry.child(t, "", "enclosure")
	if v, _ := enc.attr("", "url"); v != mediaURL {
		t.Fatalf("enclosure url = %q", v)
	}
	if v, _ := enc.attr("", "type"); v != "audio/mpeg" {
		t.Fatalf("enclosure type = %q", v)
	}
	if v, _ := enc.attr("", "length"); v != "123" {
		t.Fatalf("enclosure length = %q", v)
	}
}

func TestRSSOptionalNamespacesAndDatesOmittedWhenUnused(t *testing.T) {
	f := feed.New("News", homeURL, "Site news").AddItem(
		feed.NewItem(entryURL, "First post", entryURL).
			WithGUIDIsPermalink(true).
			WithContentText("The whole entry"),
	)
	rss, err := f.RenderRSS()
	if err != nil {
		t.Fatal(err)
	}
	root := parseXML(t, rss)
	for _, prefix := range []string{"atom", "content", "dc"} {
		if _, ok := root.attr("xmlns", prefix); ok {
			t.Fatalf("unexpected xmlns:%s attribute", prefix)
		}
	}
	if strings.Contains(rss, "<lastBuildDate>") || strings.Contains(rss, "<pubDate>") {
		t.Fatalf("unexpected date element in %s", rss)
	}
	entry := root.child(t, "", "channel").child(t, "", "item")
	guid := entry.child(t, "", "guid")
	if v, _ := guid.attr("", "isPermaLink"); v != "true" {
		t.Fatalf("guid isPermaLink = %q", v)
	}
	if guid.text != entryURL {
		t.Fatalf("guid = %q", guid.text)
	}
	if entry.child(t, "", "description").text != "The whole entry" {
		t.Fatalf("description = %q", entry.child(t, "", "description").text)
	}
}

func TestRSSInheritsFeedAuthorAndUsesExplicitBuildDate(t *testing.T) {
	epoch, _ := feed.TimestampFromUnix(0)
	f := sampleFeed(t).WithUpdated(epoch)
	f.Items[0].Authors = nil
	rss, err := f.RenderRSS()
	if err != nil {
		t.Fatal(err)
	}
	channel := parseXML(t, rss).child(t, "", "channel")
	if got := channel.child(t, "", "lastBuildDate").text; got != "Thu, 01 Jan 1970 00:00:00 +0000" {
		t.Fatalf("lastBuildDate = %q", got)
	}
	entry := channel.child(t, "", "item")
	if got := entry.child(t, nsDC, "creator").text; got != "Editorial team" {
		t.Fatalf("dc:creator = %q", got)
	}
	if len(entry.children("", "author")) != 0 {
		t.Fatalf("unexpected <author> element")
	}
}

func TestAtomHasRFC4287ConstructsAndPreservesEscapedValues(t *testing.T) {
	selfURL := "https://example.com/atom.xml?x=1&y=2"
	atom, err := sampleFeed(t).WithSelfURL(selfURL).Render(feed.FormatAtom)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(atom, "&amp;amp;") {
		t.Fatalf("expected double-escaped ampersand in HTML content")
	}
	if !strings.Contains(atom, "&quot;quoted&quot; and &apos;quoted&apos;&#13;&#10;&#9;") {
		t.Fatalf("expected escaped category term")
	}
	if strings.Contains(atom, "]]>") {
		t.Fatalf("CDATA end sequence was not escaped")
	}

	root := parseXML(t, atom)
	if root.name.Space != nsAtom || root.name.Local != "feed" {
		t.Fatalf("root = %+v", root.name)
	}
	if v, _ := root.attr("http://www.w3.org/XML/1998/namespace", "lang"); v != "nl" {
		t.Fatalf("xml:lang = %q", v)
	}
	for _, tc := range [][2]string{
		{"id", selfURL},
		{"title", "News"},
		{"subtitle", "Updates & announcements"},
		{"updated", "2026-12-14T12:00:00Z"},
		{"icon", iconURL},
		{"rights", "Example publication"},
	} {
		if got := root.child(t, nsAtom, tc[0]).text; got != tc[1] {
			t.Fatalf("feed.%s = %q, want %q", tc[0], got, tc[1])
		}
	}

	links := root.children(nsAtom, "link")
	if len(links) != 2 {
		t.Fatalf("feed links = %d, want 2", len(links))
	}
	if rel, _ := links[0].attr("", "rel"); rel != "alternate" {
		t.Fatalf("links[0].rel = %q", rel)
	}
	if href, _ := links[0].attr("", "href"); href != homeURL {
		t.Fatalf("links[0].href = %q", href)
	}
	if rel, _ := links[1].attr("", "rel"); rel != "self" {
		t.Fatalf("links[1].rel = %q", rel)
	}
	if typ, _ := links[1].attr("", "type"); typ != "application/atom+xml" {
		t.Fatalf("links[1].type = %q", typ)
	}
	if href, _ := links[1].attr("", "href"); href != selfURL {
		t.Fatalf("links[1].href = %q", href)
	}

	entry := root.child(t, nsAtom, "entry")
	if entry.child(t, nsAtom, "id").text != entryID ||
		entry.child(t, nsAtom, "title").text != "First & <update>" ||
		entry.child(t, nsAtom, "updated").text != "2026-12-14T12:00:00Z" ||
		entry.child(t, nsAtom, "published").text != "2000-02-29T01:02:03Z" ||
		entry.child(t, nsAtom, "summary").text != "Summary\r\nNext line" {
		t.Fatalf("unexpected entry fields")
	}
	content := entry.child(t, nsAtom, "content")
	if typ, _ := content.attr("", "type"); typ != "html" {
		t.Fatalf("content type = %q", typ)
	}
	if content.text != htmlBody {
		t.Fatalf("content text = %q", content.text)
	}
	if term, _ := entry.child(t, nsAtom, "category").attr("", "term"); term != category {
		t.Fatalf("category term = %q", term)
	}

	authors := entry.children(nsAtom, "author")
	if len(authors) != 2 {
		t.Fatalf("entry authors = %d, want 2", len(authors))
	}
	wantEmail := strings.Join([]string{"editor", "example.com"}, "@")
	if authors[0].child(t, nsAtom, "name").text != "News team" ||
		authors[0].child(t, nsAtom, "uri").text != "https://example.com/about" ||
		authors[0].child(t, nsAtom, "email").text != wantEmail {
		t.Fatalf("unexpected first author")
	}
	if authors[1].child(t, nsAtom, "name").text != "Production team" {
		t.Fatalf("unexpected second author")
	}

	entryLinks := entry.children(nsAtom, "link")
	if len(entryLinks) != 3 {
		t.Fatalf("entry links = %d, want 3", len(entryLinks))
	}
	if v, _ := entryLinks[1].attr("", "length"); v != "123" {
		t.Fatalf("first enclosure length = %q", v)
	}
	if v, _ := entryLinks[2].attr("", "length"); v != "456" {
		t.Fatalf("second enclosure length = %q", v)
	}
}

func TestAtomUsesEntryPublishedFallbackAndEntryOnlyAuthors(t *testing.T) {
	older, _ := feed.TimestampFromUnix(0)
	newer, _ := feed.TimestampFromUnix(1)
	f := feed.New("News", homeURL, "").WithID("urn:example:news")
	f.AddItem(
		feed.NewItem(entryID, "First post", entryURL).
			WithPublished(newer).
			WithContentText("Plain").
			WithAuthor(feed.NewAuthor("Editorial team")),
	).AddItem(
		feed.NewItem("tag:example.com,2026:second", "Second post", "https://example.com/second").
			WithUpdated(older).
			WithAuthor(feed.NewAuthor("News team")),
	)

	atom, err := f.RenderAtom()
	if err != nil {
		t.Fatal(err)
	}
	root := parseXML(t, atom)
	if root.child(t, nsAtom, "id").text != "urn:example:news" {
		t.Fatalf("feed id mismatch")
	}
	if root.child(t, nsAtom, "updated").text != "1970-01-01T00:00:01Z" {
		t.Fatalf("feed updated mismatch")
	}
	entries := root.children(nsAtom, "entry")
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	if entries[0].child(t, nsAtom, "updated").text != entries[0].child(t, nsAtom, "published").text {
		t.Fatalf("first entry updated != published")
	}
	content := entries[0].child(t, nsAtom, "content")
	if typ, _ := content.attr("", "type"); typ != "text" || content.text != "Plain" {
		t.Fatalf("unexpected content")
	}
	if entries[1].child(t, nsAtom, "updated").text != "1970-01-01T00:00:00Z" {
		t.Fatalf("second entry updated mismatch")
	}
	if len(root.children(nsAtom, "subtitle")) != 0 || len(root.children(nsAtom, "author")) != 0 {
		t.Fatalf("unexpected subtitle or feed author")
	}
}

func TestAtomRequiresTimestampsAuthorsAndAbsoluteIDs(t *testing.T) {
	updated, _ := feed.TimestampFromUnix(0)
	f := feed.New("News", homeURL, "")
	if _, err := f.RenderAtom(); !errors.Is(err, feed.ErrMissingTimestamp) {
		t.Fatalf("got %v, want ErrMissingTimestamp", err)
	}

	f.WithUpdated(updated)
	if _, err := f.RenderAtom(); !errors.Is(err, feed.ErrMissingAuthor) {
		t.Fatalf("got %v, want ErrMissingAuthor", err)
	}

	item := feed.NewItem(entryID, "First post", entryURL)
	noAuthor := f.Clone().AddItem(item.WithPublished(updated))
	if _, err := noAuthor.RenderAtom(); !errors.Is(err, feed.ErrMissingAuthor) {
		t.Fatalf("got %v, want ErrMissingAuthor", err)
	}

	f.WithAuthor(feed.NewAuthor("Editorial team"))
	if _, err := f.Clone().AddItem(item).RenderAtom(); !errors.Is(err, feed.ErrMissingTimestamp) {
		t.Fatalf("got %v, want ErrMissingTimestamp", err)
	}

	f.AddItem(item.WithPublished(updated))
	atom, err := f.RenderAtom()
	if err != nil {
		t.Fatal(err)
	}
	if parseXML(t, atom).child(t, nsAtom, "id").text != homeURL {
		t.Fatalf("expected feed link as default Atom id")
	}

	// Atom permits repeated entry IDs for revisions (RFC 4287 §4.1.1).
	f.AddItem(item.WithPublished(updated))
	if _, err := f.RenderAtom(); err != nil {
		t.Fatalf("expected repeated entry IDs to be allowed in Atom, got %v", err)
	}
	f.Items = f.Items[:1]

	f.Items[0].ID = "relative"
	_, err = f.RenderAtom()
	assertFieldErr(t, err, feed.ErrInvalidAtomID, "item.id")

	f.ID = "https:///no-host"
	_, err = f.RenderAtom()
	assertFieldErr(t, err, feed.ErrInvalidAtomID, "feed.id")
}

func TestJSONFeedShapeAndContentTextFallback(t *testing.T) {
	f := feed.New("News", homeURL, "")
	first := feed.NewItem("first", "First post", entryURL)
	second := feed.NewItem("second", "Second post", "https://example.com/second").WithSummary("Summary")
	f.AddItem(first).AddItem(second)

	out, err := f.RenderJSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["version"] != "https://jsonfeed.org/version/1.1" {
		t.Fatalf("version = %v", doc["version"])
	}
	if doc["language"] != "en" {
		t.Fatalf("language = %v", doc["language"])
	}
	for _, omitted := range []string{"description", "feed_url", "authors"} {
		if _, ok := doc[omitted]; ok {
			t.Fatalf("expected %q to be omitted", omitted)
		}
	}
	items := doc["items"].([]any)
	item0 := items[0].(map[string]any)
	item1 := items[1].(map[string]any)
	if item0["content_text"] != "" {
		t.Fatalf("items[0].content_text = %#v, want empty string", item0["content_text"])
	}
	if item1["content_text"] != "Summary" {
		t.Fatalf("items[1].content_text = %#v, want Summary", item1["content_text"])
	}
	if _, ok := item0["content_html"]; ok {
		t.Fatalf("unexpected content_html")
	}

	f.Items = nil
	f.WithoutLanguage()
	emptyOut, err := f.RenderJSON()
	if err != nil {
		t.Fatal(err)
	}
	var emptyDoc map[string]any
	if err := json.Unmarshal([]byte(emptyOut), &emptyDoc); err != nil {
		t.Fatal(err)
	}
	if emptyItems, ok := emptyDoc["items"].([]any); !ok || len(emptyItems) != 0 {
		t.Fatalf("expected empty JSON array for items, got %#v", emptyDoc["items"])
	}
	if _, ok := emptyDoc["language"]; ok {
		t.Fatalf("expected language to be omitted")
	}

	f.AddItem(first).AddItem(first)
	if _, err := f.RenderJSON(); !errors.Is(err, feed.ErrDuplicateItemID) {
		t.Fatalf("got %v, want ErrDuplicateItemID", err)
	}
}

func TestTimestampsKnownValuesAndValidation(t *testing.T) {
	cases := []struct {
		epoch   int64
		y, m, d int
		h, min  int
		s       int
		rfc3339 string
		rfc2822 string
	}{
		{0, 1970, 1, 1, 0, 0, 0, "1970-01-01T00:00:00Z", "Thu, 01 Jan 1970 00:00:00 +0000"},
		{951_782_400, 2000, 2, 29, 0, 0, 0, "2000-02-29T00:00:00Z", "Tue, 29 Feb 2000 00:00:00 +0000"},
		{4_107_542_400, 2100, 3, 1, 0, 0, 0, "2100-03-01T00:00:00Z", "Mon, 01 Mar 2100 00:00:00 +0000"},
		{1_797_249_600, 2026, 12, 14, 12, 0, 0, "2026-12-14T12:00:00Z", "Mon, 14 Dec 2026 12:00:00 +0000"},
		{253_402_300_799, 9999, 12, 31, 23, 59, 59, "9999-12-31T23:59:59Z", "Fri, 31 Dec 9999 23:59:59 +0000"},
	}

	for _, tc := range cases {
		ts, err := feed.TimestampFromYMDHMS(tc.y, tc.m, tc.d, tc.h, tc.min, tc.s)
		if err != nil {
			t.Fatalf("TimestampFromYMDHMS(%+v): %v", tc, err)
		}
		fromUnix, err := feed.TimestampFromUnix(tc.epoch)
		if err != nil {
			t.Fatalf("TimestampFromUnix(%d): %v", tc.epoch, err)
		}
		fromTime, err := feed.TimestampFromTime(time.Unix(tc.epoch, 999_999_999).UTC())
		if err != nil {
			t.Fatalf("TimestampFromTime(%d): %v", tc.epoch, err)
		}
		if ts != fromUnix || ts != fromTime || ts.Unix() != tc.epoch {
			t.Fatalf("timestamp mismatch for epoch %d", tc.epoch)
		}
		if ts.RFC3339() != tc.rfc3339 || ts.String() != tc.rfc3339 {
			t.Fatalf("RFC3339 = %q, want %q", ts.RFC3339(), tc.rfc3339)
		}
		if ts.RFC2822() != tc.rfc2822 {
			t.Fatalf("RFC2822 = %q, want %q", ts.RFC2822(), tc.rfc2822)
		}
		if !ts.Time().Equal(time.Unix(tc.epoch, 0).UTC()) {
			t.Fatalf("Time() mismatch")
		}
	}

	invalidDates := [][6]int{
		{math.MinInt32, 1, 1, 0, 0, 0},
		{1969, 12, 31, 23, 59, 59},
		{10000, 1, 1, 0, 0, 0},
		{2000, 0, 1, 0, 0, 0},
		{2000, 13, 1, 0, 0, 0},
		{2000, 1, 0, 0, 0, 0},
		{2000, 2, 30, 0, 0, 0},
		{2100, 2, 29, 0, 0, 0},
		{2000, 4, 31, 0, 0, 0},
		{2000, 1, 1, 24, 0, 0},
		{2000, 1, 1, 0, 60, 0},
		{2000, 1, 1, 0, 0, 60},
		{2000, 1, 1, -1, 0, 0},
	}
	for _, d := range invalidDates {
		if _, err := feed.TimestampFromYMDHMS(d[0], d[1], d[2], d[3], d[4], d[5]); !errors.Is(err, feed.ErrInvalidTimestamp) {
			t.Fatalf("expected ErrInvalidTimestamp for %v, got %v", d, err)
		}
	}
	for _, s := range []int64{math.MinInt64, -1, 253_402_300_800, math.MaxInt64} {
		if _, err := feed.TimestampFromUnix(s); !errors.Is(err, feed.ErrInvalidTimestamp) {
			t.Fatalf("expected ErrInvalidTimestamp for %d, got %v", s, err)
		}
	}
	if _, err := feed.TimestampFromTime(time.Time{}); !errors.Is(err, feed.ErrInvalidTimestamp) {
		t.Fatalf("expected ErrInvalidTimestamp for zero time.Time, got %v", err)
	}
}

func TestInvalidURLsFailAcrossFormatsAndFields(t *testing.T) {
	badURLs := []string{
		"javascript:alert(0)",
		"data:text/plain,news",
		"/news",
		"//example.com/news",
		"https://",
		"https:///news",
		"http://?q=1",
		"http://:443/path",
		"http://editor@/news",
		"http://example.com:bad/news",
		"https://example.com:65536",
		"https://example.com/a b",
		"https://example.com/a\nb",
		"https://example.com/a\x7fb",
		"https://example.com/a%xx",
		`https://\example.com`,
		"https://[bad-address]",
		"https://example.com/a#b#c",
		"https://example.com/a[1]",
		"https://example.com/a?x=[1]",
		"https://example.com/a#b[1]",
		"https://example.com/\xff",
	}
	for _, raw := range badURLs {
		f := feed.New("News", raw, "Site news")
		for _, format := range []feed.Format{feed.FormatRSS, feed.FormatAtom, feed.FormatJSON} {
			_, err := f.Render(format)
			assertFieldErr(t, err, feed.ErrInvalidURL, "feed.link")
		}
	}

	f := sampleFeed(t).WithSelfURL("/feed")
	_, err := f.RenderRSS()
	assertFieldErr(t, err, feed.ErrInvalidURL, "feed.self_url")

	f.SelfURL = ""
	f.Icon = "/icon"
	_, err = f.RenderAtom()
	assertFieldErr(t, err, feed.ErrInvalidURL, "feed.icon")

	f.Icon = ""
	f.Items[0].Link = "/first"
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrInvalidURL, "item.link")

	f.Items[0].Link = entryURL
	f.Items[0].Authors[0].URL = "/about"
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrInvalidURL, "author.url")

	f.Items[0].Authors[0].URL = ""
	f.Items[0].Enclosures[0].URL = "/audio"
	_, err = f.RenderRSS()
	assertFieldErr(t, err, feed.ErrInvalidURL, "enclosure.url")

	f.Items[0].Enclosures = nil
	f.Items[0].GUIDIsPermalink = true
	_, err = f.RenderRSS()
	assertFieldErr(t, err, feed.ErrInvalidURL, "item.id")

	for _, good := range []string{
		"http://example.com",
		"HTTPS://example.test:8443/path",
		"https://[2001:db8::1]:443/",
		"https://[2001:db8::1]:8443/feed#top",
		entryURL,
	} {
		if _, err := feed.New("News", good, "Site news").RenderJSON(); err != nil {
			t.Fatalf("rejected valid URL %q: %v", good, err)
		}
	}
}

func TestBlankRequiredFieldsAndMalformedEmailRejected(t *testing.T) {
	f := sampleFeed(t)
	f.Description = ""
	_, err := f.RenderRSS()
	assertFieldErr(t, err, feed.ErrMissingField, "feed.description")
	if _, err := f.RenderAtom(); err != nil {
		t.Fatalf("Atom should accept empty description, got %v", err)
	}
	if _, err := f.RenderJSON(); err != nil {
		t.Fatalf("JSON should accept empty description, got %v", err)
	}

	f.Title = "\x00 \t"
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrMissingField, "feed.title")

	f.Title = "News"
	f.Link = ""
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrMissingField, "feed.link")

	f.Link = homeURL
	f.Items[0].Title = ""
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrMissingField, "item.title")

	f.Items[0].Title = "First post"
	f.Items[0].ID = ""
	_, err = f.RenderAtom()
	assertFieldErr(t, err, feed.ErrMissingField, "item.id")

	f.Items[0].ID = entryID
	f.Items[0].Link = ""
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrMissingField, "item.link")

	f.Items[0].Link = entryURL
	f.Items[0].Enclosures[0].MIMEType = " "
	_, err = f.RenderAtom()
	assertFieldErr(t, err, feed.ErrMissingField, "enclosure.mime_type")

	f.Items[0].Enclosures = nil
	f.Authors[0].Name = ""
	_, err = f.RenderJSON()
	assertFieldErr(t, err, feed.ErrMissingField, "author.name")

	f.Authors[0].Name = "News team"
	for _, email := range []string{
		"editor",
		"editor@",
		"@example.com",
		"editor @example.com",
		"editor@@example.com",
		"editor@example..com",
	} {
		f.Authors[0].Email = email
		if _, err := f.RenderAtom(); !errors.Is(err, feed.ErrInvalidEmail) {
			t.Fatalf("accepted bad email %q: %v", email, err)
		}
	}
}

func TestAtomIDMIMELanguageRSSDescriptionAndGUIDRegressions(t *testing.T) {
	ts, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Valid file:/// Atom ID passes.
	if _, err := feed.New("News", homeURL, "Site news").
		WithAuthor(feed.NewAuthor("Editorial team")).
		WithUpdated(ts).
		WithID("file:///path/to/item").
		RenderAtom(); err != nil {
		t.Fatalf("rejected file:/// Atom ID: %v", err)
	}

	// Malformed Atom IDs rejected.
	for _, badID := range []string{
		"tag:example.com,2026:post[1]",
		"urn:example:item#a#b",
		"https://example.com/a#b#c",
		"javascript:alert(1)",
		"data:text/plain,hi",
	} {
		_, err := feed.New("News", homeURL, "Site news").
			WithAuthor(feed.NewAuthor("Editorial team")).
			WithUpdated(ts).
			WithID(badID).
			RenderAtom()
		assertFieldErr(t, err, feed.ErrInvalidAtomID, "feed.id")
	}

	// Malformed MIME types rejected across all formats.
	for _, badMIME := range []string{
		"audio",
		"audio/",
		"/mpeg",
		"audio/mpeg/extra",
		"audio/mpeg; badparam",
		"audio/ogg; codecs = opus",
		`audio/ogg; codecs="unterminated`,
	} {
		item := feed.NewItem(entryID, "Post", entryURL).
			WithPublished(ts).
			WithEnclosure(feed.NewEnclosure(mediaURL, 10, badMIME))
		f := feed.New("News", homeURL, "Site news").
			WithAuthor(feed.NewAuthor("Editorial team")).
			AddItem(item)
		for _, format := range []feed.Format{feed.FormatRSS, feed.FormatAtom, feed.FormatJSON} {
			if _, err := f.Render(format); !errors.Is(err, feed.ErrInvalidMIMEType) {
				t.Fatalf("format %s accepted bad MIME %q: %v", format, badMIME, err)
			}
		}
	}

	for _, goodMIME := range []string{
		`audio/ogg; codecs="opus"`,
		`application/example; p="a;b"`,
		`text/plain; charset=utf-8; note="escaped \"quote\""`,
	} {
		item := feed.NewItem(entryID, "Post", entryURL).
			WithPublished(ts).
			WithEnclosure(feed.NewEnclosure(mediaURL, 10, goodMIME))
		f := feed.New("News", homeURL, "Site news").
			WithAuthor(feed.NewAuthor("Editorial team")).
			AddItem(item)
		if _, err := f.RenderRSS(); err != nil {
			t.Fatalf("rejected valid MIME %q: %v", goodMIME, err)
		}
	}

	// Malformed BCP 47 language tags rejected; valid tags pass.
	for _, badLang := range []string{
		" ",
		"en_US",
		"-en",
		"en-",
		"en--US",
		"123",
		"en US",
		"x",
		"en-u",
		"i-foo",
		"en-u-ca-u-tz",
	} {
		f := feed.New("News", homeURL, "Site news").
			WithAuthor(feed.NewAuthor("Editorial team")).
			WithUpdated(ts).
			WithLanguage(badLang)
		for _, format := range []feed.Format{feed.FormatRSS, feed.FormatAtom, feed.FormatJSON} {
			if _, err := f.Render(format); !errors.Is(err, feed.ErrInvalidLanguage) {
				t.Fatalf("format %s accepted bad language %q: %v", format, badLang, err)
			}
		}
	}
	for _, goodLang := range []string{
		"en",
		"en-US",
		"zh-Hant-TW",
		"es-419",
		"i-klingon",
		"en-u-ca-gregory",
		"x-custom-1",
	} {
		f := feed.New("News", homeURL, "Site news").
			WithAuthor(feed.NewAuthor("Editorial team")).
			WithUpdated(ts).
			WithLanguage(goodLang)
		if _, err := f.RenderAtom(); err != nil {
			t.Fatalf("Atom rejected valid language %q: %v", goodLang, err)
		}
		if _, err := f.RenderJSON(); err != nil {
			t.Fatalf("JSON rejected valid language %q: %v", goodLang, err)
		}
	}

	// RSS plain-text summary & content_text fallback are HTML-escaped.
	htmlTextFeed := feed.New("News", homeURL, "Site news").AddItem(
		feed.NewItem("item-2", "Post", entryURL).WithContentText("Plain <script>alert(1)</script>"),
	)
	rssTextXML, err := htmlTextFeed.RenderRSS()
	if err != nil {
		t.Fatal(err)
	}
	item2 := parseXML(t, rssTextXML).child(t, "", "channel").child(t, "", "item")
	if got := item2.child(t, "", "description").text; got != "Plain &lt;script&gt;alert(1)&lt;/script&gt;" {
		t.Fatalf("description = %q", got)
	}

	// RSS rejects GUIDs with characters that XML serialization would strip.
	badGUIDFeed := feed.New("News", homeURL, "Site news").
		AddItem(feed.NewItem("ab", "First", entryURL)).
		AddItem(feed.NewItem("a\x00b", "Second", entryURL))
	if _, err := badGUIDFeed.RenderRSS(); !errors.Is(err, feed.ErrInvalidItemID) {
		t.Fatalf("got %v, want ErrInvalidItemID", err)
	}

	// JSON Feed rejects malformed UTF-8 item IDs so invalid bytes cannot collide
	// with U+FFFD after JSON serialization.
	badJSONIDFeed := feed.New("News", homeURL, "Site news").
		AddItem(feed.NewItem("post\xff", "First", entryURL)).
		AddItem(feed.NewItem("post\ufffd", "Second", entryURL))
	if _, err := badJSONIDFeed.RenderJSON(); !errors.Is(err, feed.ErrInvalidItemID) {
		t.Fatalf("got %v, want ErrInvalidItemID for invalid UTF-8 JSON item ID", err)
	}

	// ASCII-only case folding: reject Unicode fold lookalikes (long s, Kelvin K)
	// while accepting ordinary ASCII uppercase.
	_, err = feed.New("News", "http\u017f://example.com/", "Site news").RenderRSS()
	assertFieldErr(t, err, feed.ErrInvalidURL, "feed.link")
	_, err = feed.New("News", homeURL, "Site news").
		WithAuthor(feed.NewAuthor("Editorial team")).
		WithUpdated(ts).
		WithID("http\u017f://example.com/").
		RenderAtom()
	assertFieldErr(t, err, feed.ErrInvalidAtomID, "feed.id")
	if _, err := feed.New("News", homeURL, "Site news").
		WithLanguage("i-\u212alingon").
		RenderJSON(); !errors.Is(err, feed.ErrInvalidLanguage) {
		t.Fatalf("got %v, want ErrInvalidLanguage for Kelvin K language tag", err)
	}
	if _, err := feed.New("News", "HTTPS://example.com", "Site news").
		WithLanguage("I-KLINGON").
		RenderJSON(); err != nil {
		t.Fatalf("rejected ASCII uppercase scheme/language: %v", err)
	}

	// Unknown format and nil feed fail cleanly.
	if _, err := feed.New("News", homeURL, "Site news").Render(feed.Format("unknown")); !errors.Is(err, feed.ErrInvalidFormat) {
		t.Fatalf("got %v, want ErrInvalidFormat", err)
	}
	if feed.Format("unknown").ContentType() != "" {
		t.Fatalf("expected empty ContentType for unknown format")
	}
	var nilFeed *feed.Feed
	_, err = nilFeed.RenderRSS()
	assertFieldErr(t, err, feed.ErrMissingField, "feed.title")
}
