package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

func TestMoveFeedBetweenCategories(t *testing.T) {
	test.NewTempApp(t)
	dir := t.TempDir()
	s, _ := store.Load(dir)
	now := time.Now()
	a := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, now)
	s.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta", Category: "Art"}, now)

	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())

	u.MoveFeed(a, "Art")
	if a.Category != "Art" {
		t.Fatalf("after move, category = %q, want Art", a.Category)
	}

	// The change is persisted: a fresh load from the same dir sees it.
	reloaded, _ := store.Load(dir)
	if f := reloaded.Find("https://a.example/feed"); f == nil || f.Category != "Art" {
		t.Fatalf("move should be saved to disk; got %+v", f)
	}

	// Dropping onto Uncategorised clears the stored category.
	u.MoveFeed(a, store.Uncategorised)
	if a.Category != "" {
		t.Errorf("Uncategorised should store an empty category, got %q", a.Category)
	}

	// Moving to the category it is already in is a no-op (no panic, stays put).
	u.MoveFeed(a, store.Uncategorised)
	if a.Category != "" {
		t.Errorf("no-op move changed the category to %q", a.Category)
	}
}

func TestRenameCategory(t *testing.T) {
	test.NewTempApp(t)
	dir := t.TempDir()
	s, _ := store.Load(dir)
	now := time.Now()
	a := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, now)
	b := s.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta", Category: "Tech"}, now)
	c := s.Add(&store.Feed{URL: "https://c.example/feed", Title: "Gamma", Category: "Art"}, now)

	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())
	u.SelectCategory("Tech")

	u.RenameCategory("Tech", "  Technology  ") // trims
	if a.Category != "Technology" || b.Category != "Technology" {
		t.Fatalf("both Tech feeds should move: a=%q b=%q", a.Category, b.Category)
	}
	if c.Category != "Art" {
		t.Errorf("a feed in another category should be untouched, got %q", c.Category)
	}
	if u.sel.cat != "Technology" {
		t.Errorf("the selected category should follow the rename, got %q", u.sel.cat)
	}
	reloaded, _ := store.Load(dir)
	if f := reloaded.Find("https://a.example/feed"); f == nil || f.Category != "Technology" {
		t.Fatalf("rename should persist; got %+v", f)
	}

	// Blank or unchanged names are no-ops.
	u.RenameCategory("Technology", "   ")
	if a.Category != "Technology" {
		t.Errorf("blank rename should be a no-op, got %q", a.Category)
	}
}

func TestSelectCategoryFiltersGrid(t *testing.T) {
	test.NewTempApp(t)
	s, _ := store.Load(t.TempDir())
	now := time.Now()
	a := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, now)
	b := s.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta", Category: "Tech"}, now)
	c := s.Add(&store.Feed{URL: "https://c.example/feed", Title: "Gamma", Category: "Art"}, now)
	a.Items = []*store.Item{{GUID: "a1", Published: now, Feed: a}}
	b.Items = []*store.Item{{GUID: "b1", Published: now, Feed: b}}
	c.Items = []*store.Item{{GUID: "c1", Published: now, Feed: c}}

	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())

	u.SelectCategory("Tech")
	if u.sel.feed != nil {
		t.Error("selecting a category should clear any single-feed selection")
	}
	if len(u.grid.items) != 2 {
		t.Fatalf("Tech category should show 2 items, got %d", len(u.grid.items))
	}
	if u.grid.title.Text != "Tech" {
		t.Errorf("title = %q, want Tech", u.grid.title.Text)
	}

	// Selecting a single feed clears the category selection.
	u.SelectFeed(c)
	if u.sel.cat != "" {
		t.Error("selecting a feed should clear the category selection")
	}
	if len(u.grid.items) != 1 {
		t.Errorf("single feed should show 1 item, got %d", len(u.grid.items))
	}

	// When a category's last feed leaves it, a stale selection falls back to all.
	u.SelectCategory("Art")
	u.MoveFeed(c, "Tech")
	if u.sel.cat != "" {
		t.Errorf("emptied category should fall back to all feeds, got %q", u.sel.cat)
	}
}
