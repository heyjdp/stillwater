package ui

import (
	"testing"
	"time"

	"github.com/heyjdp/stillwater/internal/store"
)

func TestSelectionVerbsAreMutuallyExclusive(t *testing.T) {
	var s selection
	f := &store.Feed{URL: "u", Title: "T"}

	s.selectFeed(f)
	if s.feed != f || s.cat != "" {
		t.Fatalf("selectFeed should set the feed and clear the category, got feed=%v cat=%q", s.feed, s.cat)
	}
	s.selectCategory("Tech")
	if s.feed != nil || s.cat != "Tech" {
		t.Fatalf("selectCategory should set the category and clear the feed, got feed=%v cat=%q", s.feed, s.cat)
	}
	s.all()
	if s.feed != nil || s.cat != "" {
		t.Fatalf("all should clear both, got feed=%v cat=%q", s.feed, s.cat)
	}
}

func TestSelectionFeedRemoved(t *testing.T) {
	var s selection
	f := &store.Feed{URL: "a"}
	g := &store.Feed{URL: "b"}
	s.selectFeed(f)

	s.feedRemoved(g) // a different feed was removed
	if s.feed != f {
		t.Fatal("removing a non-selected feed must not change the selection")
	}
	s.feedRemoved(f) // the selected feed was removed
	if s.feed != nil {
		t.Fatal("removing the selected feed should return to all feeds")
	}
}

func TestSelectionCategoryRenamed(t *testing.T) {
	var s selection
	s.selectCategory("Tech")

	s.categoryRenamed("Art", "Science") // a different category was renamed
	if s.cat != "Tech" {
		t.Fatalf("renaming a non-selected category must not change the selection, got %q", s.cat)
	}
	s.categoryRenamed("Tech", "  Technology  ") // the selected category was renamed
	if s.cat != "Technology" {
		t.Fatalf("the selection should follow the rename (trimmed), got %q", s.cat)
	}
}

func TestSelectionResolveMapsStateToQueryAndTitle(t *testing.T) {
	s, _ := store.Load(t.TempDir())
	now := time.Now()
	f := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, now)
	g := s.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta", Category: "Art"}, now)
	f.Merge([]*store.Item{{GUID: "a1", Title: "Post A"}}, now)
	g.Merge([]*store.Item{{GUID: "b1", Title: "Post B"}}, now)

	guids := func(items []*store.Item) map[string]bool {
		m := map[string]bool{}
		for _, it := range items {
			m[it.GUID] = true
		}
		return m
	}

	var sel selection

	// Default: all feeds — every post, whatever its feed or category.
	items, title := sel.resolve(s)
	if title != "All feeds" {
		t.Fatalf("default selection title = %q, want All feeds", title)
	}
	if got := guids(items); !got["a1"] || !got["b1"] {
		t.Fatalf("all-feeds view should include both posts, got %v", got)
	}

	// One feed — only that feed's posts.
	sel.selectFeed(f)
	items, title = sel.resolve(s)
	if title != "Alpha" {
		t.Fatalf("feed selection title = %q, want the feed title", title)
	}
	if got := guids(items); len(got) != 1 || !got["a1"] {
		t.Fatalf("feed selection should show only that feed's post, got %v", got)
	}

	// One category — only posts from feeds in that category.
	sel.selectCategory("Tech")
	items, title = sel.resolve(s)
	if title != "Tech" {
		t.Fatalf("category selection title = %q, want Tech", title)
	}
	if got := guids(items); len(got) != 1 || !got["a1"] {
		t.Fatalf("category selection should show only Tech posts, got %v", got)
	}
}

func TestSelectionResolveRepairsVanishedCategory(t *testing.T) {
	s, _ := store.Load(t.TempDir())
	s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, time.Now())

	var sel selection
	sel.selectCategory("Ghost") // a category with no feeds

	_, title := sel.resolve(s)
	if title != "All feeds" {
		t.Fatalf("a category with no feeds should fall back to all feeds, got %q", title)
	}
	if sel.cat != "" {
		t.Fatalf("resolve should clear the vanished category, still %q", sel.cat)
	}
}

func TestSelectionErrNote(t *testing.T) {
	var s selection
	if s.errNote() != "" {
		t.Fatal("all-feeds view should have no error note")
	}

	s.selectFeed(&store.Feed{URL: "a"})
	if s.errNote() != "" {
		t.Fatal("a healthy feed should have no error note")
	}

	bad := &store.Feed{URL: "b", LastError: "boom"}
	s.selectFeed(bad)
	if s.errNote() != "couldn't refresh" {
		t.Fatalf("a feed that failed to refresh should show the note, got %q", s.errNote())
	}

	s.selectCategory("Tech")
	if s.errNote() != "" {
		t.Fatal("a category view should not show a per-feed error note")
	}
}
