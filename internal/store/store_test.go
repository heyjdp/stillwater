package store

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func TestRemove(t *testing.T) {
	s := &Store{}
	a := s.Add(&Feed{URL: "a", Title: "Alpha"}, t0)
	b := s.Add(&Feed{URL: "b", Title: "Beta"}, t0)
	s.RecordOpen(&Item{Feed: a}, t0)
	s.RecordOpen(&Item{Feed: b}, t0)

	if !s.Remove("a") {
		t.Fatal("Remove(a) should report true")
	}
	if s.Find("a") != nil {
		t.Error("feed a should be gone")
	}
	if s.Find("b") == nil {
		t.Error("feed b should remain")
	}
	for _, e := range s.Opens {
		if e.Feed == "a" {
			t.Error("open events for the removed feed should be purged")
		}
	}
	if len(s.Opens) != 1 {
		t.Errorf("want 1 open event left (for b), got %d", len(s.Opens))
	}
	if s.Remove("nope") {
		t.Error("removing an unknown URL should report false")
	}
}

func TestItemsForCategory(t *testing.T) {
	s := &Store{}
	a := s.Add(&Feed{URL: "a", Title: "Alpha", Category: "Tech"}, t0)
	b := s.Add(&Feed{URL: "b", Title: "Beta", Category: " Tech "}, t0) // CategoryName trims to "Tech"
	c := s.Add(&Feed{URL: "c", Title: "Gamma", Category: "Art"}, t0)
	u := s.Add(&Feed{URL: "u", Title: "Unfiled"}, t0) // Uncategorised

	a.Items = []*Item{{GUID: "a1", Published: t0.Add(1 * time.Hour), Feed: a}}
	b.Items = []*Item{{GUID: "b1", Published: t0.Add(3 * time.Hour), Feed: b}}
	c.Items = []*Item{{GUID: "c1", Published: t0.Add(2 * time.Hour), Feed: c}}
	u.Items = []*Item{{GUID: "u1", Published: t0.Add(4 * time.Hour), Feed: u}}

	// CategoryName trims surrounding space, so "Tech" collects both a and b, newest first.
	got := s.ItemsForCategory("Tech")
	if len(got) != 2 || got[0].GUID != "b1" || got[1].GUID != "a1" {
		t.Fatalf("ItemsForCategory(Tech) = %v, want [b1 a1] newest first", guids(got))
	}
	if got := s.ItemsForCategory("Art"); len(got) != 1 || got[0].GUID != "c1" {
		t.Errorf("ItemsForCategory(Art) = %v, want [c1]", guids(got))
	}
	if got := s.ItemsForCategory(Uncategorised); len(got) != 1 || got[0].GUID != "u1" {
		t.Errorf("ItemsForCategory(Uncategorised) = %v, want [u1]", guids(got))
	}
	if got := s.ItemsForCategory("Nope"); len(got) != 0 {
		t.Errorf("ItemsForCategory of an unused category should be empty, got %v", guids(got))
	}

	for _, c := range []string{"Tech", "Art", Uncategorised} {
		if !s.HasCategory(c) {
			t.Errorf("HasCategory(%q) = false, want true", c)
		}
	}
	if s.HasCategory("Nope") {
		t.Error("HasCategory of an unused category should be false")
	}
}

func TestRenameCategory(t *testing.T) {
	s := &Store{}
	a := s.Add(&Feed{URL: "a", Title: "Alpha", Category: "Tech"}, t0)
	b := s.Add(&Feed{URL: "b", Title: "Beta", Category: " Tech "}, t0) // trims to "Tech"
	c := s.Add(&Feed{URL: "c", Title: "Gamma", Category: "Art"}, t0)

	if n := s.RenameCategory("Tech", "  Technology  "); n != 2 {
		t.Fatalf("RenameCategory moved %d feeds, want 2", n)
	}
	if a.Category != "Technology" || b.Category != "Technology" {
		t.Errorf("both feeds should be Technology: a=%q b=%q", a.Category, b.Category)
	}
	if c.Category != "Art" {
		t.Errorf("an unrelated feed changed: %q", c.Category)
	}
	if n := s.RenameCategory("Nope", "X"); n != 0 {
		t.Errorf("renaming an unused category should change nothing, got %d", n)
	}
}

func guids(items []*Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.GUID
	}
	return out
}

func TestOrderingByCategoryThenScore(t *testing.T) {
	s := &Store{}
	a := s.Add(&Feed{URL: "a", Title: "Alpha", Category: "Tech"}, t0.Add(-60*24*time.Hour))
	b := s.Add(&Feed{URL: "b", Title: "Beta", Category: "Tech"}, t0.Add(-60*24*time.Hour))
	c := s.Add(&Feed{URL: "c", Title: "Gamma", Category: "art"}, t0.Add(-60*24*time.Hour))
	d := s.Add(&Feed{URL: "d", Title: "Delta"}, t0.Add(-60*24*time.Hour))
	// Beta was opened more recently and more often than Alpha.
	for i := 0; i < 3; i++ {
		s.RecordOpen(&Item{Feed: b}, t0.Add(-time.Duration(i)*time.Hour))
	}
	s.RecordOpen(&Item{Feed: a}, t0.Add(-40*24*time.Hour))
	g := s.Ordered(t0)
	if len(g) != 3 || g[0].Category != "art" || g[1].Category != "Tech" || g[2].Category != Uncategorised {
		t.Fatalf("category order: %+v", g)
	}
	if g[1].Feeds[0] != b || g[1].Feeds[1] != a || g[0].Feeds[0] != c || g[2].Feeds[0] != d {
		t.Fatalf("feed order wrong")
	}
}

func TestOldOpensDecay(t *testing.T) {
	s := &Store{}
	f := s.Add(&Feed{URL: "x"}, t0.Add(-365*24*time.Hour))
	s.RecordOpen(&Item{Feed: f}, t0.Add(-HalfLife))
	if got := s.Score(f, t0); got < 0.49 || got > 0.51 {
		t.Fatalf("score after one half-life = %v", got)
	}
}

func TestHasNew(t *testing.T) {
	f := &Feed{URL: "x"}
	f.Merge([]*Item{{GUID: "1"}}, t0)
	if f.HasNew(t0.Add(time.Minute)) {
		t.Fatal("item seen before baseline should not be new")
	}
	f.Merge([]*Item{{GUID: "1"}, {GUID: "2"}}, t0.Add(2*time.Hour))
	if !f.HasNew(t0.Add(time.Hour)) {
		t.Fatal("item fetched after baseline should be new")
	}
	f.LastViewed = t0.Add(3 * time.Hour)
	if f.HasNew(t0.Add(time.Hour)) {
		t.Fatal("viewing the feed should clear the ball")
	}
}

func TestHasUnread(t *testing.T) {
	f := &Feed{}
	if f.HasUnread() {
		t.Fatal("a feed with no items has nothing unread")
	}
	f.Items = []*Item{{Read: true}, {Read: true}}
	if f.HasUnread() {
		t.Fatal("all items read: HasUnread should be false")
	}
	f.Items = append(f.Items, &Item{Read: false})
	if !f.HasUnread() {
		t.Fatal("one unread item: HasUnread should be true regardless of when seen")
	}
}

func TestSubscriptionsRoundTrip(t *testing.T) {
	s := &Store{}
	s.Add(&Feed{URL: "b", Title: "Beta", Category: "Tech"}, t0)
	s.Add(&Feed{URL: "a", Title: "Alpha", Category: "Tech"}, t0)
	s.Add(&Feed{URL: "u", Title: "Unfiled"}, t0) // Uncategorised
	s.Add(&Feed{URL: "art", Title: "Arty", Category: "Art"}, t0)

	subs := s.Subscriptions()
	if subs.Version != subscriptionsVersion {
		t.Fatalf("version = %d", subs.Version)
	}
	// Stable order: category A–Z (Uncategorised last), then title.
	gotURLs := make([]string, len(subs.Feeds))
	for i, f := range subs.Feeds {
		gotURLs[i] = f.URL
	}
	want := []string{"art", "a", "b", "u"}
	for i := range want {
		if gotURLs[i] != want[i] {
			t.Fatalf("order = %v, want %v", gotURLs, want)
		}
	}

	dir := t.TempDir()
	path := dir + "/feeds.json"
	if err := WriteSubscriptions(path, subs); err != nil {
		t.Fatal(err)
	}
	// Recreate on a "new machine": a fresh store imports every feed.
	fresh := &Store{}
	read, err := ReadSubscriptions(path)
	if err != nil {
		t.Fatal(err)
	}
	if added := fresh.ImportSubscriptions(read, t0); added != 4 {
		t.Fatalf("imported %d, want 4", added)
	}
	if f := fresh.Find("art"); f == nil || f.Category != "Art" || f.Title != "Arty" {
		t.Fatalf("round-trip lost a feed's fields: %+v", f)
	}
}

func TestImportSubscriptionsIsAdditive(t *testing.T) {
	s := &Store{}
	s.Add(&Feed{URL: "a", Title: "Alpha"}, t0)
	// "a" already present, "b" is new, blank URL ignored.
	subs := Subscriptions{Feeds: []FeedExport{
		{URL: "a", Title: "Alpha changed"},
		{URL: "b", Title: "Beta"},
		{URL: "  "},
	}}
	if added := s.ImportSubscriptions(subs, t0); added != 1 {
		t.Fatalf("added = %d, want 1", added)
	}
	if len(s.Feeds) != 2 {
		t.Fatalf("feeds = %d, want 2 (no duplicate, no blank)", len(s.Feeds))
	}
	if s.Find("a").Title != "Alpha" {
		t.Fatal("import must not overwrite an existing feed")
	}
}

// ExampleStore_Subscriptions shows the shape of the portable feeds file
// (what WriteSubscriptions writes), the one you commit to a dotfiles repo.
func ExampleStore_Subscriptions() {
	s := &Store{}
	s.Add(&Feed{
		URL:      "https://example.com/feed.xml",
		SiteURL:  "https://example.com/",
		Title:    "Example",
		Category: "Tech",
	}, time.Time{})
	b, _ := json.MarshalIndent(s.Subscriptions(), "", "  ")
	fmt.Println(string(b))
	// Output:
	// {
	//   "version": 1,
	//   "feeds": [
	//     {
	//       "url": "https://example.com/feed.xml",
	//       "site_url": "https://example.com/",
	//       "title": "Example",
	//       "category": "Tech"
	//     }
	//   ]
	// }
}

func TestReadSubscriptionsMissingIsEmpty(t *testing.T) {
	subs, err := ReadSubscriptions(t.TempDir() + "/does-not-exist.json")
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if len(subs.Feeds) != 0 {
		t.Fatalf("missing file should be empty, got %d feeds", len(subs.Feeds))
	}
}

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	s, _ := Load(dir)
	f := s.Add(&Feed{URL: "x", Title: "X"}, t0)
	f.Merge([]*Item{{GUID: "1", Title: "Hello"}}, t0)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Load(dir)
	if err != nil || len(s2.Feeds) != 1 || s2.Feeds[0].Items[0].Feed != s2.Feeds[0] {
		t.Fatalf("reload: %v %+v", err, s2)
	}
}
