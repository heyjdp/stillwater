package ui

import (
	"net/url"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

func TestReadBuildDetails(t *testing.T) {
	t.Parallel()
	info := &debug.BuildInfo{
		Deps: []*debug.Module{{Path: "fyne.io/fyne/v2", Version: "v2.8.5"}},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "2411ba7c0ffee1234567890"},
			{Key: "vcs.time", Value: "2026-12-28T15:00:00Z"},
			{Key: "vcs.modified", Value: "true"},
		},
	}
	d := readBuildDetails("v0.1.0", info, true)
	if d.Version != "v0.1.0" || d.Commit != "2411ba7c0ffe-modified" || d.Built != "2026-12-28T15:00:00Z" || d.Fyne != "v2.8.5" {
		t.Fatalf("details = %+v", d)
	}
	if d.Platform != runtime.GOOS+"/"+runtime.GOARCH || d.Go != runtime.Version() {
		t.Fatalf("platform = %q, go = %q", d.Platform, d.Go)
	}

	// No build info (some test binaries), and no version from ldflags.
	d = readBuildDetails("", nil, false)
	if d.Version != "dev" || d.Commit != "" {
		t.Fatalf("details without build info = %+v", d)
	}

	// A dirty tree with no revision recorded adds nothing on its own.
	d = readBuildDetails("v0.1.0", &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.modified", Value: "true"}}}, true)
	if d.Commit != "" {
		t.Fatalf("commit = %q, want none", d.Commit)
	}
}

func TestBuildDetails_String(t *testing.T) {
	t.Parallel()
	d := buildDetails{
		Version: "v0.1.0", Commit: "2411ba7c0ffe", Built: "2026-12-28T15:00:00Z",
		Go: "go1.27.5", Platform: "darwin/arm64", Fyne: "v2.8.5",
	}
	want := "Stillwater v0.1.0\nCommit: 2411ba7c0ffe (2026-12-28T15:00:00Z)\nPlatform: darwin/arm64, go1.27.5, Fyne v2.8.5\n"
	if got := d.String(); got != want {
		t.Fatalf("String() =\n%s\nwant\n%s", got, want)
	}
}

func TestIssueURL_CarriesTheDetails(t *testing.T) {
	t.Parallel()
	details := "Stillwater v0.1.0 & co + #1 100%\n"
	link := issueURL(details)
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "github.com" || u.Path != "/heyjdp/stillwater/issues/new" {
		t.Fatalf("link = %s", link)
	}
	if body := u.Query().Get("body"); !strings.Contains(body, details) || !strings.Contains(body, "personal details") {
		t.Fatalf("body = %q", body)
	}
}

// TestShowAbout_DisplaysBuildAndCopies shows the dialog and checks it carries
// the build details and that Copy details puts the same text on the clipboard.
func TestShowAbout_DisplaysBuildAndCopies(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(Theme{}) // custom text sizes resolve (see appWithItems)
	s, _ := store.Load(t.TempDir())
	w := test.NewTempWindow(t, widget.NewLabel(""))
	u := New(w, s, fetch.New(t.TempDir()))
	u.Version = "v0.1.0"

	u.showAbout()

	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("expected the About dialog to be open")
	}
	label := findLabel(top, func(l *widget.Label) bool { return strings.HasPrefix(l.Text, "Stillwater v0.1.0") })
	if label == nil {
		t.Fatal("the About dialog shows no build details")
	}
	for _, want := range []string{"Stillwater v0.1.0", runtime.GOOS + "/" + runtime.GOARCH} {
		if !strings.Contains(label.Text, want) {
			t.Fatalf("About shows %q, missing %q", label.Text, want)
		}
	}

	copyBtn := findButton(top, "Copy details")
	if copyBtn == nil {
		t.Fatal("the About dialog has no Copy details button")
	}
	test.Tap(copyBtn)
	if got, want := a.Clipboard().Content(), u.aboutDetails().String(); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
	if copyBtn.Text != "Copied" {
		t.Errorf("the button should confirm the copy, shows %q", copyBtn.Text)
	}
}

// findLabel returns the first *widget.Label under o for which pred is true.
func findLabel(o fyne.CanvasObject, pred func(*widget.Label) bool) *widget.Label {
	var hit *widget.Label
	walkObjects(o, func(c fyne.CanvasObject) {
		if l, ok := c.(*widget.Label); ok && hit == nil && pred(l) {
			hit = l
		}
	})
	return hit
}

// findButton returns the first *widget.Button under o with the given label.
func findButton(o fyne.CanvasObject, text string) *widget.Button {
	var hit *widget.Button
	walkObjects(o, func(c fyne.CanvasObject) {
		if b, ok := c.(*widget.Button); ok && hit == nil && b.Text == text {
			hit = b
		}
	})
	return hit
}

// walkObjects visits o and every canvas object nested within it, descending
// into containers, pop-ups and widget renderers. The visited set guards against
// the cycles a renderer graph can contain.
func walkObjects(o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	seen := map[fyne.CanvasObject]bool{}
	var rec func(fyne.CanvasObject)
	rec = func(c fyne.CanvasObject) {
		if c == nil || seen[c] {
			return
		}
		seen[c] = true
		visit(c)
		switch t := c.(type) {
		case *fyne.Container:
			for _, child := range t.Objects {
				rec(child)
			}
		case *widget.PopUp:
			rec(t.Content)
		default:
			if w, ok := c.(fyne.Widget); ok {
				for _, child := range test.WidgetRenderer(w).Objects() {
					rec(child)
				}
			}
		}
	}
	rec(o)
}
