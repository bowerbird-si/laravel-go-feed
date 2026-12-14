package feed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const jsonFeedVersion = "https://jsonfeed.org/version/1.1"

type jsonDocument struct {
	Version     string       `json:"version"`
	Title       string       `json:"title"`
	HomePageURL string       `json:"home_page_url"`
	FeedURL     string       `json:"feed_url,omitempty"`
	Description string       `json:"description,omitempty"`
	Language    string       `json:"language,omitempty"`
	Icon        string       `json:"icon,omitempty"`
	Authors     []jsonAuthor `json:"authors,omitempty"`
	Items       []jsonItem   `json:"items"`
}

type jsonItem struct {
	ID            string           `json:"id"`
	URL           string           `json:"url"`
	Title         string           `json:"title"`
	Summary       string           `json:"summary,omitempty"`
	ContentHTML   string           `json:"content_html,omitempty"`
	ContentText   *string          `json:"content_text,omitempty"`
	DatePublished string           `json:"date_published,omitempty"`
	DateModified  string           `json:"date_modified,omitempty"`
	Authors       []jsonAuthor     `json:"authors,omitempty"`
	Tags          []string         `json:"tags,omitempty"`
	Attachments   []jsonAttachment `json:"attachments,omitempty"`
}

type jsonAuthor struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type jsonAttachment struct {
	URL         string `json:"url"`
	MIMEType    string `json:"mime_type"`
	SizeInBytes uint64 `json:"size_in_bytes"`
}

func renderJSON(f *Feed) (string, error) {
	seen := make(map[string]struct{}, len(f.Items))
	items := make([]jsonItem, 0, len(f.Items))
	for _, item := range f.Items {
		if !utf8.ValidString(item.ID) {
			return "", ErrInvalidItemID
		}
		if _, exists := seen[item.ID]; exists {
			return "", ErrDuplicateItemID
		}
		seen[item.ID] = struct{}{}
		items = append(items, toJSONItem(item))
	}

	var authors []jsonAuthor
	if len(f.Authors) > 0 {
		authors = make([]jsonAuthor, 0, len(f.Authors))
		for _, a := range f.Authors {
			authors = append(authors, toJSONAuthor(a))
		}
	}

	doc := jsonDocument{
		Version:     jsonFeedVersion,
		Title:       f.Title,
		HomePageURL: f.Link,
		FeedURL:     f.SelfURL,
		Description: f.Description,
		Language:    f.Language,
		Icon:        f.Icon,
		Authors:     authors,
		Items:       items,
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return "", fmt.Errorf("could not serialize JSON Feed: %w", err)
	}
	return string(bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})), nil
}

func toJSONItem(item Item) jsonItem {
	var contentText *string
	if item.ContentText != "" {
		v := item.ContentText
		contentText = &v
	} else if item.ContentHTML == "" {
		v := item.Summary
		contentText = &v
	}

	var datePublished string
	if item.Published != nil {
		datePublished = item.Published.RFC3339()
	}
	var dateModified string
	if item.Updated != nil {
		dateModified = item.Updated.RFC3339()
	}

	var authors []jsonAuthor
	if len(item.Authors) > 0 {
		authors = make([]jsonAuthor, 0, len(item.Authors))
		for _, a := range item.Authors {
			authors = append(authors, toJSONAuthor(a))
		}
	}

	var attachments []jsonAttachment
	if len(item.Enclosures) > 0 {
		attachments = make([]jsonAttachment, 0, len(item.Enclosures))
		for _, enc := range item.Enclosures {
			attachments = append(attachments, jsonAttachment{
				URL:         enc.URL,
				MIMEType:    enc.MIMEType,
				SizeInBytes: enc.Length,
			})
		}
	}

	return jsonItem{
		ID:            item.ID,
		URL:           item.Link,
		Title:         item.Title,
		Summary:       item.Summary,
		ContentHTML:   item.ContentHTML,
		ContentText:   contentText,
		DatePublished: datePublished,
		DateModified:  dateModified,
		Authors:       authors,
		Tags:          item.Categories,
		Attachments:   attachments,
	}
}

func toJSONAuthor(a Author) jsonAuthor {
	return jsonAuthor{
		Name: a.Name,
		URL:  a.URL,
	}
}
