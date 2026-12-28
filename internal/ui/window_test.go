package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

func TestWindowSizePersistence(t *testing.T) {
	test.NewTempApp(t)
	s, _ := store.Load(t.TempDir())

	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	w.SetContent(u.Content())
	w.Resize(fyne.NewSize(1000, 700))
	u.saveWindowSize()

	// A second window (same app → same preferences) restores the saved size.
	w2 := test.NewTempWindow(t, widget.NewLabel(""))
	u2 := New(w2, s, fetch.New(t.TempDir()))
	u2.RestoreWindowSize(1280, 820)
	if got := w2.Canvas().Size(); got.Width != 1000 || got.Height != 700 {
		t.Fatalf("restored size = %v, want 1000x700", got)
	}
}

func TestWindowSizeDefaultOnFirstLaunch(t *testing.T) {
	test.NewTempApp(t)
	s, _ := store.Load(t.TempDir())
	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	u.RestoreWindowSize(1280, 820) // nothing saved yet
	if got := w.Canvas().Size(); got.Width != 1280 || got.Height != 820 {
		t.Fatalf("first-launch size = %v, want the 1280x820 default", got)
	}
}
