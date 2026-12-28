package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

func appWithItems(t *testing.T, read ...bool) (*App, *store.Feed) {
	t.Helper()
	a := test.NewTempApp(t)
	// Use the Stillwater theme so the custom card sizes (stillwaterCardTitle,
	// stillwaterCardBody) resolve. Under Fyne's default test theme they read as
	// 0, and laying out a card's title label at a zero text size trips a
	// slice-bounds underflow in Fyne v2.8.5's RichText word-wrap
	// (panic in howManyRunesFit). demo_test sets the theme for the same reason.
	a.Settings().SetTheme(Theme{})
	s, _ := store.Load(t.TempDir())
	now := time.Now()
	f := s.Add(&store.Feed{URL: "https://a.example/feed", Title: "Alpha"}, now)
	for i, r := range read {
		f.Items = append(f.Items, &store.Item{
			GUID: string(rune('a' + i)), Title: "Post", Published: now.Add(-time.Duration(i) * time.Hour),
			Read: r, Feed: f,
		})
	}
	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())
	u.Reload()
	return u, f
}

func TestMarkAllRead(t *testing.T) {
	u, f := appWithItems(t, false, false, true)
	u.MarkAllRead()
	for _, it := range f.Items {
		if !it.Read {
			t.Fatalf("every post should be read after MarkAllRead, %q is not", it.GUID)
		}
	}
	if f.HasUnread() {
		t.Error("feed should have no unread posts (blue ball clears)")
	}
}

func TestUnreadOnlyFilter(t *testing.T) {
	u, _ := appWithItems(t, false, true, false) // 2 unread, 1 read
	g := u.grid
	if len(g.items) != 3 {
		t.Fatalf("all 3 posts should show initially, got %d", len(g.items))
	}
	g.toggleUnreadOnly()
	if !g.unreadOnly || len(g.items) != 2 {
		t.Fatalf("unread-only should show 2 posts, got %d (on=%v)", len(g.items), g.unreadOnly)
	}
	for _, it := range g.items {
		if it.Read {
			t.Error("a read post leaked through the unread-only filter")
		}
	}
	g.toggleUnreadOnly()
	if g.unreadOnly || len(g.items) != 3 {
		t.Fatalf("toggling off should restore all 3, got %d", len(g.items))
	}
}

func TestKeyboardCursorMoves(t *testing.T) {
	u, _ := appWithItems(t, false, false, false, false)
	g := u.grid

	u.onKey(&fyne.KeyEvent{Name: fyne.KeyRight}) // first press focuses card 0
	if g.cursor != 0 {
		t.Fatalf("first Right should focus card 0, got %d", g.cursor)
	}
	u.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if g.cursor != 1 {
		t.Fatalf("Right should advance to 1, got %d", g.cursor)
	}
	u.onKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if g.cursor != 0 {
		t.Fatalf("Left should go back to 0, got %d", g.cursor)
	}
	// Clamp at the end.
	for i := 0; i < 10; i++ {
		u.onKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	if g.cursor != len(g.items)-1 {
		t.Fatalf("cursor should clamp at last card %d, got %d", len(g.items)-1, g.cursor)
	}
	// Escape clears the focus ring.
	u.onKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if g.cursor != -1 {
		t.Fatalf("Escape should clear the cursor, got %d", g.cursor)
	}
}

func TestCursorStaysInRangeAfterReload(t *testing.T) {
	u, f := appWithItems(t, false, false, false)
	g := u.grid
	g.cursor = 2
	// Mark two read, then filter to unread-only: the list shrinks to 1.
	f.Items[0].Read, f.Items[1].Read = true, true
	g.toggleUnreadOnly()
	if g.cursor >= len(g.items) {
		t.Fatalf("cursor %d should be clamped into the %d-item list", g.cursor, len(g.items))
	}
}
