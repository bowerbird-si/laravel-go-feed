package feed_test

import (
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-feed"
)

func buildPodcastFeed() (*feed.Feed, error) {
	published, err := feed.TimestampFromYMDHMS(2026, 12, 14, 12, 0, 0)
	if err != nil {
		return nil, err
	}
	episode := feed.NewItem(
		"tag:example.com,2026:episode-1",
		"Episode 1: Launch",
		"https://example.com/episodes/1",
	).
		WithSummary("An overview of the release.").
		WithContentHTML("<p>Full episode notes.</p>").
		WithPublished(published).
		WithCategory("releases").
		WithEnclosure(feed.NewEnclosure(
			"https://example.com/media/episode-1.mp3",
			12_345_678,
			"audio/mpeg",
		))

	return feed.New("Podcast", "https://example.com", "Weekly audio updates.").
		WithSelfURL("https://example.com/feed.xml").
		WithAuthor(
			feed.NewAuthor("Editorial team").
				WithURL("https://example.com/team"),
		).
		AddItem(episode), nil
}

func TestCookbookPodcastFeedAndTimeConversion(t *testing.T) {
	f, err := buildPodcastFeed()
	if err != nil {
		t.Fatal(err)
	}
	rss, err := f.RenderRSS()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rss, "<content:encoded>") || !strings.Contains(rss, `type="audio/mpeg"`) {
		t.Fatalf("unexpected podcast RSS: %s", rss)
	}
	atom, err := f.RenderAtom()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(atom, `rel="enclosure"`) {
		t.Fatalf("unexpected podcast Atom: %s", atom)
	}
	jsonOut, err := f.RenderJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(jsonOut, `"size_in_bytes":12345678`) {
		t.Fatalf("unexpected podcast JSON: %s", jsonOut)
	}

	publishedAt := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ts, err := feed.TimestampFromTime(publishedAt)
	if err != nil {
		t.Fatal(err)
	}
	item := feed.NewItem("tag:example.com,2026:1", "Update", "https://example.com/1").
		WithPublished(ts)
	if item.Published.RFC3339() != "2026-12-14T12:00:00Z" {
		t.Fatalf("unexpected RFC3339: %s", item.Published.RFC3339())
	}
}
