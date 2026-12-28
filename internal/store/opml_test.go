package store

import (
	"strings"
	"testing"
)

func TestOPMLRoundTrip(t *testing.T) {
	s := &Store{}
	s.Add(&Feed{URL: "https://b.example/feed", SiteURL: "https://b.example/", Title: "Beta", Category: "Tech"}, t0)
	s.Add(&Feed{URL: "https://a.example/feed", SiteURL: "https://a.example/", Title: "Alpha", Category: "Tech"}, t0)
	s.Add(&Feed{URL: "https://u.example/feed", SiteURL: "https://u.example/", Title: "Unfiled"}, t0) // Uncategorised
	s.Add(&Feed{URL: "https://art.example/feed", Title: "Arty", Category: "Art"}, t0)

	data, err := ExportOPML(s.Subscriptions())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `xmlUrl="https://a.example/feed"`) {
		t.Fatalf("export missing a feed URL:\n%s", data)
	}

	// Import into a fresh store reproduces the feeds and their categories.
	subs, err := ParseOPML(data)
	if err != nil {
		t.Fatal(err)
	}
	s2 := &Store{}
	if added := s2.ImportSubscriptions(subs, t0); added != 4 {
		t.Fatalf("imported %d feeds, want 4", added)
	}
	want := map[string]string{ // url -> display category
		"https://a.example/feed":   "Tech",
		"https://b.example/feed":   "Tech",
		"https://art.example/feed": "Art",
		"https://u.example/feed":   Uncategorised,
	}
	for url, cat := range want {
		f := s2.Find(url)
		if f == nil {
			t.Errorf("feed %s missing after import", url)
			continue
		}
		if CategoryName(f.Category) != cat {
			t.Errorf("feed %s category = %q, want %q", url, CategoryName(f.Category), cat)
		}
	}
}

func TestParseOPMLCategoryAttribute(t *testing.T) {
	// A flat OPML where category comes from the attribute, not nesting.
	data := []byte(`<opml version="2.0"><body>
<outline type="rss" text="X" xmlUrl="https://x.example/feed" category="News"/>
<outline type="rss" text="Y" xmlUrl="https://y.example/feed"/>
</body></opml>`)
	subs, err := ParseOPML(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(subs.Feeds) != 2 {
		t.Fatalf("got %d feeds, want 2", len(subs.Feeds))
	}
	byURL := map[string]FeedExport{}
	for _, f := range subs.Feeds {
		byURL[f.URL] = f
	}
	if byURL["https://x.example/feed"].Category != "News" {
		t.Errorf("category attribute should be honoured, got %q", byURL["https://x.example/feed"].Category)
	}
	if CategoryName(byURL["https://y.example/feed"].Category) != Uncategorised {
		t.Errorf("feed with no category should be Uncategorised")
	}
}
