package feedsfile

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/heyjdp/stillwater/internal/store"
)

func TestSaveThenLoadRoundTrips(t *testing.T) {
	now := time.Now()
	src, _ := store.Load(t.TempDir())
	src.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha", Category: "Tech"}, now)
	src.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta"}, now)

	f := New(filepath.Join(t.TempDir(), "feeds.json"))
	if err := f.Save(src); err != nil {
		t.Fatal(err)
	}

	dst, _ := store.Load(t.TempDir())
	n, err := f.LoadInto(dst, now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("added = %d, want 2", n)
	}
	if g := dst.Find("https://a.example/feed"); g == nil || g.Category != "Tech" {
		t.Errorf("Alpha not imported with its category: %+v", g)
	}
}

// LoadInto adds; it never re-adds a feed the store already has.
func TestLoadIntoIsAdditive(t *testing.T) {
	now := time.Now()
	src, _ := store.Load(t.TempDir())
	src.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha"}, now)
	f := New(filepath.Join(t.TempDir(), "feeds.json"))
	if err := f.Save(src); err != nil {
		t.Fatal(err)
	}

	dst, _ := store.Load(t.TempDir())
	dst.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha"}, now) // already subscribed
	if n, _ := f.LoadInto(dst, now); n != 0 {
		t.Errorf("re-importing an existing feed should add 0, got %d", n)
	}
}

// An empty path disables the file: both operations are no-ops.
func TestDisabledFileIsNoOp(t *testing.T) {
	now := time.Now()
	s, _ := store.Load(t.TempDir())
	f := New("")
	if n, err := f.LoadInto(s, now); n != 0 || err != nil {
		t.Errorf("disabled LoadInto = (%d, %v), want (0, nil)", n, err)
	}
	if err := f.Save(s); err != nil {
		t.Errorf("disabled Save = %v, want nil", err)
	}
}

// A missing file imports nothing and is not an error.
func TestMissingFileLoadsNothing(t *testing.T) {
	now := time.Now()
	s, _ := store.Load(t.TempDir())
	f := New(filepath.Join(t.TempDir(), "nope.json"))
	if n, err := f.LoadInto(s, now); err != nil || n != 0 {
		t.Errorf("missing file = (%d, %v), want (0, nil)", n, err)
	}
}
