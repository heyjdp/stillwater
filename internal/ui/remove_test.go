package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

func TestRemoveFeed(t *testing.T) {
	test.NewTempApp(t)
	s, _ := store.Load(t.TempDir())
	now := time.Now()
	a := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha"}, now)
	s.Add(&store.Feed{URL: "https://b.example/feed", Title: "Beta"}, now)

	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())
	u.SelectFeed(a) // select the feed we'll remove

	u.RemoveFeed(a)

	if s.Find("https://a.example/feed") != nil {
		t.Error("removed feed should be gone from the store")
	}
	if s.Find("https://b.example/feed") == nil {
		t.Error("other feed should remain")
	}
	if u.sel.feed != nil {
		t.Error("removing the selected feed should return to the all-feeds view")
	}

	// Removing again (or an unknown feed) is a harmless no-op.
	u.RemoveFeed(a)
}
