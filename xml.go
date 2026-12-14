package feed

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	nsAtom    = "http://www.w3.org/2005/Atom"
	nsDC      = "http://purl.org/dc/elements/1.1/"
	nsContent = "http://purl.org/rss/1.0/modules/content/"
)

type xmlAttr struct {
	name  string
	value string
}

func renderRSS(f *Feed) (string, error) {
	if err := requireText("feed.description", f.Description); err != nil {
		return "", err
	}

	attrs := []xmlAttr{{name: "version", value: "2.0"}}
	if f.SelfURL != "" {
		attrs = append(attrs, xmlAttr{name: "xmlns:atom", value: nsAtom})
	}
	needDC := false
	needContent := false
	for _, item := range f.Items {
		authors := rssAuthors(f, item)
		if len(authors) > 1 {
			needDC = true
		} else {
			for _, a := range authors {
				if a.Email == "" {
					needDC = true
					break
				}
			}
		}
		if item.ContentHTML != "" {
			needContent = true
		}
	}
	if needDC {
		attrs = append(attrs, xmlAttr{name: "xmlns:dc", value: nsDC})
	}
	if needContent {
		attrs = append(attrs, xmlAttr{name: "xmlns:content", value: nsContent})
	}

	x := newXMLWriter()
	x.start("rss", attrs)
	x.start("channel", nil)
	x.element("title", f.Title)
	x.element("link", f.Link)
	x.element("description", f.Description)
	x.optional("language", f.Language)
	x.optional("copyright", f.Copyright)
	if f.SelfURL != "" {
		x.empty("atom:link", []xmlAttr{
			{name: "href", value: f.SelfURL},
			{name: "rel", value: "self"},
			{name: "type", value: "application/rss+xml"},
		})
	}
	if f.Icon != "" {
		x.start("image", nil)
		x.element("url", f.Icon)
		x.element("title", f.Title)
		x.element("link", f.Link)
		x.end("image")
	}
	if updated, ok := f.updateTime(); ok {
		x.element("lastBuildDate", updated.RFC2822())
	}
	for _, item := range f.Items {
		if err := validateRSSGUID(item.ID); err != nil {
			return "", err
		}
		if item.GUIDIsPermalink {
			if err := validateURL("item.id", item.ID); err != nil {
				return "", err
			}
		}
		renderRSSItem(x, item, rssAuthors(f, item))
	}
	x.end("channel")
	x.end("rss")
	return x.String(), nil
}

func rssAuthors(f *Feed, item Item) []Author {
	if len(item.Authors) == 0 {
		return f.Authors
	}
	return item.Authors
}

func renderRSSItem(x *xmlWriter, item Item, authors []Author) {
	x.start("item", nil)
	x.element("title", item.Title)
	x.element("link", item.Link)
	plain := item.Summary
	if plain == "" {
		plain = item.ContentText
	}
	if plain != "" {
		x.element("description", escapeHTML(plain))
	}
	x.optional("content:encoded", item.ContentHTML)
	permalink := "false"
	if item.GUIDIsPermalink {
		permalink = "true"
	}
	x.textElement("guid", item.ID, []xmlAttr{{name: "isPermaLink", value: permalink}})
	if item.Published != nil {
		x.element("pubDate", item.Published.RFC2822())
	}

	wroteAuthor := false
	for _, author := range authors {
		if author.Email != "" && !wroteAuthor {
			name := strings.Join(strings.Fields(author.Name), " ")
			name = strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`).Replace(name)
			x.element("author", author.Email+" ("+name+")")
			wroteAuthor = true
		} else {
			x.element("dc:creator", author.Name)
		}
	}
	for _, category := range item.Categories {
		x.element("category", category)
	}
	if len(item.Enclosures) > 0 {
		enc := item.Enclosures[0]
		x.empty("enclosure", []xmlAttr{
			{name: "url", value: enc.URL},
			{name: "length", value: strconv.FormatUint(enc.Length, 10)},
			{name: "type", value: enc.MIMEType},
		})
	}
	x.end("item")
}

func renderAtom(f *Feed) (string, error) {
	id := f.ID
	if id == "" {
		id = f.SelfURL
	}
	if id == "" {
		id = f.Link
	}
	if err := validateAtomID("feed.id", id); err != nil {
		return "", err
	}
	updated, ok := f.updateTime()
	if !ok {
		return "", ErrMissingTimestamp
	}
	if len(f.Authors) == 0 && len(f.Items) == 0 {
		return "", ErrMissingAuthor
	}

	attrs := []xmlAttr{{name: "xmlns", value: nsAtom}}
	if f.Language != "" {
		attrs = append(attrs, xmlAttr{name: "xml:lang", value: f.Language})
	}
	x := newXMLWriter()
	x.start("feed", attrs)
	x.element("id", id)
	x.element("title", f.Title)
	if hasText(f.Description) {
		x.element("subtitle", f.Description)
	}
	x.empty("link", []xmlAttr{
		{name: "rel", value: "alternate"},
		{name: "href", value: f.Link},
	})
	if f.SelfURL != "" {
		x.empty("link", []xmlAttr{
			{name: "rel", value: "self"},
			{name: "type", value: "application/atom+xml"},
			{name: "href", value: f.SelfURL},
		})
	}
	x.element("updated", updated.RFC3339())
	x.optional("icon", f.Icon)
	x.optional("rights", f.Copyright)
	for _, author := range f.Authors {
		renderAtomAuthor(x, author)
	}
	hasFeedAuthor := len(f.Authors) > 0
	for _, item := range f.Items {
		if err := renderAtomEntry(x, item, hasFeedAuthor); err != nil {
			return "", err
		}
	}
	x.end("feed")
	return x.String(), nil
}

func renderAtomEntry(x *xmlWriter, item Item, hasFeedAuthor bool) error {
	if err := validateAtomID("item.id", item.ID); err != nil {
		return err
	}
	updated := item.Updated
	if updated == nil {
		updated = item.Published
	}
	if updated == nil {
		return ErrMissingTimestamp
	}
	if !hasFeedAuthor && len(item.Authors) == 0 {
		return ErrMissingAuthor
	}

	x.start("entry", nil)
	x.element("id", item.ID)
	x.element("title", item.Title)
	x.element("updated", updated.RFC3339())
	if item.Published != nil {
		x.element("published", item.Published.RFC3339())
	}
	x.empty("link", []xmlAttr{
		{name: "rel", value: "alternate"},
		{name: "href", value: item.Link},
	})
	x.optional("summary", item.Summary)
	if item.ContentHTML != "" {
		x.textElement("content", item.ContentHTML, []xmlAttr{{name: "type", value: "html"}})
	} else if item.ContentText != "" {
		x.textElement("content", item.ContentText, []xmlAttr{{name: "type", value: "text"}})
	}
	for _, author := range item.Authors {
		renderAtomAuthor(x, author)
	}
	for _, term := range item.Categories {
		x.empty("category", []xmlAttr{{name: "term", value: term}})
	}
	for _, enc := range item.Enclosures {
		x.empty("link", []xmlAttr{
			{name: "rel", value: "enclosure"},
			{name: "href", value: enc.URL},
			{name: "type", value: enc.MIMEType},
			{name: "length", value: strconv.FormatUint(enc.Length, 10)},
		})
	}
	x.end("entry")
	return nil
}

func renderAtomAuthor(x *xmlWriter, author Author) {
	x.start("author", nil)
	x.element("name", author.Name)
	x.optional("uri", author.URL)
	x.optional("email", author.Email)
	x.end("author")
}

func escapeHTML(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		i += size
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

type xmlWriter struct {
	b strings.Builder
}

func newXMLWriter() *xmlWriter {
	x := &xmlWriter{}
	x.b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	return x
}

func (x *xmlWriter) String() string {
	return x.b.String()
}

func (x *xmlWriter) start(name string, attrs []xmlAttr) {
	x.open(name, attrs)
	x.b.WriteByte('>')
}

func (x *xmlWriter) empty(name string, attrs []xmlAttr) {
	x.open(name, attrs)
	x.b.WriteString("/>")
}

func (x *xmlWriter) open(name string, attrs []xmlAttr) {
	x.b.WriteByte('<')
	x.b.WriteString(name)
	for _, attr := range attrs {
		x.b.WriteByte(' ')
		x.b.WriteString(attr.name)
		x.b.WriteString(`="`)
		x.escape(attr.value)
		x.b.WriteByte('"')
	}
}

func (x *xmlWriter) end(name string) {
	x.b.WriteString("</")
	x.b.WriteString(name)
	x.b.WriteByte('>')
}

func (x *xmlWriter) element(name, value string) {
	x.textElement(name, value, nil)
}

func (x *xmlWriter) optional(name, value string) {
	if value != "" {
		x.element(name, value)
	}
}

func (x *xmlWriter) textElement(name, value string, attrs []xmlAttr) {
	x.start(name, attrs)
	x.escape(value)
	x.end(name)
}

func (x *xmlWriter) escape(value string) {
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		i += size
		if !xmlCharacter(r) {
			continue
		}
		switch r {
		case '&':
			x.b.WriteString("&amp;")
		case '<':
			x.b.WriteString("&lt;")
		case '>':
			x.b.WriteString("&gt;")
		case '"':
			x.b.WriteString("&quot;")
		case '\'':
			x.b.WriteString("&apos;")
		case '\t':
			x.b.WriteString("&#9;")
		case '\n':
			x.b.WriteString("&#10;")
		case '\r':
			x.b.WriteString("&#13;")
		default:
			x.b.WriteRune(r)
		}
	}
}
