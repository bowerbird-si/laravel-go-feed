package feed

import "slices"

// Author is a person or organization credited for a feed or entry.
type Author struct {
	// Name is the required display name.
	Name string
	// Email is an optional email address. JSON Feed omits email addresses.
	Email string
	// URL is an optional HTTP or HTTPS author profile URL.
	URL string
}

// NewAuthor creates an [Author] with a display name.
func NewAuthor(name string) Author {
	return Author{Name: name}
}

// WithEmail returns a copy of the author with Email set.
func (a Author) WithEmail(email string) Author {
	a.Email = email
	return a
}

// WithURL returns a copy of the author with URL set.
func (a Author) WithURL(rawURL string) Author {
	a.URL = rawURL
	return a
}

// Enclosure is a media attachment and its metadata.
type Enclosure struct {
	// URL is the HTTP or HTTPS URL of the attachment.
	URL string
	// Length is the size of the attachment in bytes.
	Length uint64
	// MIMEType is the RFC 9110 media type of the attachment.
	MIMEType string
}

// NewEnclosure creates an [Enclosure] with its URL, byte length, and MIME type.
func NewEnclosure(rawURL string, length uint64, mimeType string) Enclosure {
	return Enclosure{
		URL:      rawURL,
		Length:   length,
		MIMEType: mimeType,
	}
}

// Item is an entry shared across RSS 2.0, Atom 1.0, and JSON Feed 1.1.
type Item struct {
	// ID is the stable item identifier. Atom requires an absolute IRI.
	ID string
	// Title is the display title of the entry.
	Title string
	// Link is the HTTP or HTTPS URL of the entry.
	Link string
	// Summary is a short plain-text description of the entry.
	Summary string
	// ContentHTML is publisher-supplied HTML markup. Atom prefers it over plain text.
	ContentHTML string
	// ContentText is the plain-text entry body.
	ContentText string
	// Published is the optional original publication time.
	Published *Timestamp
	// Updated is the optional most recent modification time.
	Updated *Timestamp
	// Authors holds entry authors in insertion order.
	Authors []Author
	// Categories holds categories or tags in insertion order.
	Categories []string
	// Enclosures holds attached media in insertion order. RSS emits the first enclosure.
	Enclosures []Enclosure
	// GUIDIsPermalink marks the RSS GUID as a permanent HTTP or HTTPS URL.
	GUIDIsPermalink bool
}

// NewItem creates an [Item] with no optional metadata, authors, categories, or
// enclosures.
func NewItem(id, title, link string) Item {
	return Item{
		ID:    id,
		Title: title,
		Link:  link,
	}
}

// WithSummary returns a copy of the item with Summary set.
func (i Item) WithSummary(summary string) Item {
	i.Summary = summary
	return i
}

// WithContentHTML returns a copy of the item with ContentHTML set.
func (i Item) WithContentHTML(html string) Item {
	i.ContentHTML = html
	return i
}

// WithContentText returns a copy of the item with ContentText set.
func (i Item) WithContentText(text string) Item {
	i.ContentText = text
	return i
}

// WithPublished returns a copy of the item with Published set.
func (i Item) WithPublished(ts Timestamp) Item {
	v := ts
	i.Published = &v
	return i
}

// WithUpdated returns a copy of the item with Updated set.
func (i Item) WithUpdated(ts Timestamp) Item {
	v := ts
	i.Updated = &v
	return i
}

// WithAuthor returns a copy of the item with author appended.
func (i Item) WithAuthor(author Author) Item {
	i.Authors = append(slices.Clip(i.Authors), author)
	return i
}

// WithCategory returns a copy of the item with category appended.
func (i Item) WithCategory(category string) Item {
	i.Categories = append(slices.Clip(i.Categories), category)
	return i
}

// WithEnclosure returns a copy of the item with enclosure appended.
func (i Item) WithEnclosure(enclosure Enclosure) Item {
	i.Enclosures = append(slices.Clip(i.Enclosures), enclosure)
	return i
}

// WithGUIDIsPermalink returns a copy of the item with GUIDIsPermalink set.
func (i Item) WithGUIDIsPermalink(isPermalink bool) Item {
	i.GUIDIsPermalink = isPermalink
	return i
}

// Feed represents a syndication feed and its entries in insertion order.
type Feed struct {
	// Title is the display title of the feed.
	Title string
	// Link is the HTTP or HTTPS URL of the associated website.
	Link string
	// Description describes the feed. RSS requires a non-blank value.
	Description string
	// ID is an optional explicit absolute Atom identifier. When empty, Atom
	// resolves the feed ID from SelfURL or Link.
	ID string
	// SelfURL is the optional HTTP or HTTPS URL of this feed document.
	SelfURL string
	// Language is the optional BCP 47 language tag. [New] sets it to "en".
	// Leave empty (or call [Feed.WithoutLanguage]) to omit it.
	Language string
	// Updated is the optional explicit last update time. When nil, the latest
	// timestamp across all items is used.
	Updated *Timestamp
	// Icon is the optional HTTP or HTTPS URL of the feed icon.
	Icon string
	// Copyright is an optional copyright notice for RSS and Atom.
	Copyright string
	// Authors holds feed authors in insertion order.
	Authors []Author
	// Items holds entries in the order supplied by the caller.
	Items []Item
}

// New creates a [*Feed] with Language set to "en" and an empty item list.
func New(title, link, description string) *Feed {
	return &Feed{
		Title:       title,
		Link:        link,
		Description: description,
		Language:    "en",
	}
}

// Clone returns a deep copy of the feed so callers can customize per-format
// fields such as SelfURL without mutating a shared instance.
func (f *Feed) Clone() *Feed {
	if f == nil {
		return nil
	}
	cp := *f
	if f.Updated != nil {
		u := *f.Updated
		cp.Updated = &u
	}
	cp.Authors = slices.Clone(f.Authors)
	if len(f.Items) > 0 {
		cp.Items = make([]Item, len(f.Items))
		for idx, item := range f.Items {
			itemCopy := item
			if item.Published != nil {
				p := *item.Published
				itemCopy.Published = &p
			}
			if item.Updated != nil {
				u := *item.Updated
				itemCopy.Updated = &u
			}
			itemCopy.Authors = slices.Clone(item.Authors)
			itemCopy.Categories = slices.Clone(item.Categories)
			itemCopy.Enclosures = slices.Clone(item.Enclosures)
			cp.Items[idx] = itemCopy
		}
	} else {
		cp.Items = nil
	}
	return &cp
}

// WithID sets the explicit Atom identifier and returns f.
func (f *Feed) WithID(id string) *Feed {
	f.ID = id
	return f
}

// WithSelfURL sets the URL of this feed document and returns f.
func (f *Feed) WithSelfURL(rawURL string) *Feed {
	f.SelfURL = rawURL
	return f
}

// WithLanguage sets the BCP 47 language tag and returns f.
func (f *Feed) WithLanguage(language string) *Feed {
	f.Language = language
	return f
}

// WithoutLanguage clears the feed language tag so it is omitted from rendered
// output, and returns f.
func (f *Feed) WithoutLanguage() *Feed {
	f.Language = ""
	return f
}

// WithUpdated sets the explicit last update time and returns f.
func (f *Feed) WithUpdated(ts Timestamp) *Feed {
	v := ts
	f.Updated = &v
	return f
}

// WithIcon sets the feed icon URL and returns f.
func (f *Feed) WithIcon(rawURL string) *Feed {
	f.Icon = rawURL
	return f
}

// WithCopyright sets the copyright notice and returns f.
func (f *Feed) WithCopyright(copyright string) *Feed {
	f.Copyright = copyright
	return f
}

// WithAuthor appends a feed-level author and returns f.
func (f *Feed) WithAuthor(author Author) *Feed {
	f.Authors = append(f.Authors, author)
	return f
}

// AddItem appends an entry and returns f.
func (f *Feed) AddItem(item Item) *Feed {
	f.Items = append(f.Items, item)
	return f
}

// Render validates and renders the feed in the selected [Format].
func (f *Feed) Render(format Format) (string, error) {
	switch format {
	case FormatRSS:
		return f.RenderRSS()
	case FormatAtom:
		return f.RenderAtom()
	case FormatJSON:
		return f.RenderJSON()
	default:
		return "", ErrInvalidFormat
	}
}

// RenderRSS validates and renders RSS 2.0 XML. Items can omit publication dates.
func (f *Feed) RenderRSS() (string, error) {
	if err := validateFeed(f); err != nil {
		return "", err
	}
	return renderRSS(f)
}

// RenderAtom validates and renders Atom 1.0 (RFC 4287) XML.
//
// Each entry needs an update or publication time. Supply a feed author or at
// least one author on every entry. An empty feed needs a feed author and an
// explicit feed update time.
func (f *Feed) RenderAtom() (string, error) {
	if err := validateFeed(f); err != nil {
		return "", err
	}
	return renderAtom(f)
}

// RenderJSON validates and renders JSON Feed 1.1.
//
// An entry without HTML or text content uses its summary as content_text. If it
// also has no summary, content_text is an empty string.
func (f *Feed) RenderJSON() (string, error) {
	if err := validateFeed(f); err != nil {
		return "", err
	}
	return renderJSON(f)
}

func (f *Feed) updateTime() (Timestamp, bool) {
	if f.Updated != nil {
		return *f.Updated, true
	}
	var latest Timestamp
	found := false
	for _, item := range f.Items {
		for _, candidate := range []*Timestamp{item.Updated, item.Published} {
			if candidate == nil {
				continue
			}
			if !found || candidate.Compare(latest) > 0 {
				latest = *candidate
				found = true
			}
		}
	}
	return latest, found
}
