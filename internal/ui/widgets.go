package ui

import (
	"hash/fnv"
	"image/color"
	"os"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/store"
)

// tap makes any canvas object clickable. onSecondary, when set, handles a
// right-click / two-finger (secondary) tap — used for the rail context menu.
type tap struct {
	widget.BaseWidget
	content     fyne.CanvasObject
	onTap       func()
	onSecondary func(*fyne.PointEvent)
	onDragged   func(*fyne.DragEvent)
	onDragEnd   func()
}

func newTap(c fyne.CanvasObject, f func()) *tap {
	t := &tap{content: c, onTap: f}
	t.ExtendBaseWidget(t)
	return t
}
func (t *tap) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(t.content) }
func (t *tap) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *tap) TappedSecondary(e *fyne.PointEvent) {
	if t.onSecondary != nil {
		t.onSecondary(e)
	}
}

// Dragged/DragEnd make the tile draggable (used to move a rail feed between
// categories). A press without movement still fires Tapped, so selection by
// click is unaffected.
func (t *tap) Dragged(e *fyne.DragEvent) {
	if t.onDragged != nil {
		t.onDragged(e)
	}
}

func (t *tap) DragEnd() {
	if t.onDragEnd != nil {
		t.onDragEnd()
	}
}

// maxWidth centres its child and caps its width to a comfortable reading measure.
type maxWidth struct{ w float32 }

func (m maxWidth) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	w := min(size.Width, m.w)
	for _, o := range objs {
		o.Move(fyne.NewPos((size.Width-w)/2, 0))
		o.Resize(fyne.NewSize(w, size.Height))
	}
}

func (m maxWidth) MinSize(objs []fyne.CanvasObject) fyne.Size {
	s := fyne.NewSize(0, 0)
	for _, o := range objs {
		s = s.Max(o.MinSize())
	}
	return s
}

func fixed(o fyne.CanvasObject, s fyne.Size) fyne.CanvasObject { return container.NewGridWrap(s, o) }

// FeedIcon shows the site's cached icon, or a coloured letter tile when there is none.
func FeedIcon(f *store.Feed, size float32) fyne.CanvasObject {
	if f.IconFile != "" {
		if _, err := os.Stat(f.IconFile); err == nil {
			img := canvas.NewImageFromFile(f.IconFile)
			img.FillMode = canvas.ImageFillContain
			img.CornerRadius = size * 0.22
			img.ScaleMode = canvas.ImageScaleSmooth
			bg := canvas.NewRectangle(color.White)
			bg.CornerRadius = size * 0.22
			return fixed(container.NewStack(bg, img), fyne.NewSquareSize(size))
		}
	}
	return letterTile(f.Title, size)
}

func letterTile(name string, size float32) fyne.CanvasObject {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name)) // fnv's Write never returns an error
	palette := []color.NRGBA{{0x00, 0x8E, 0xB3, 0xFF}, {0x7B, 0x4D, 0xD6, 0xFF}, {0x2E, 0x8B, 0x57, 0xFF}, {0xC2, 0x41, 0x5B, 0xFF}, {0x1F, 0x3A, 0x8A, 0xFF}, {0x8D, 0x6E, 0x2F, 0xFF}}
	bg := canvas.NewRectangle(palette[h.Sum32()%uint32(len(palette))])
	bg.CornerRadius = size * 0.22
	letter := "?"
	for _, r := range strings.TrimPrefix(strings.TrimPrefix(name, "The "), "the ") {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letter = strings.ToUpper(string(r))
			break
		}
	}
	t := canvas.NewText(letter, color.White)
	t.TextStyle.Bold = true
	t.TextSize = size * 0.48
	return fixed(container.NewStack(bg, container.NewCenter(t)), fyne.NewSquareSize(size))
}

// cornerBall overlays a small blue ball on the top-right corner of o (unread).
func cornerBall(o fyne.CanvasObject, show bool, d float32) fyne.CanvasObject {
	if !show {
		return o
	}
	ball := canvas.NewCircle(col(colorNewBall))
	ball.StrokeColor = col(colorRail)
	ball.StrokeWidth = 2
	return container.New(ballLayout{d, false}, o, ball)
}

// errorMark overlays a small muted dot on the bottom-right corner of o when
// show — a calm, colourless signal that the feed failed to refresh.
func errorMark(o fyne.CanvasObject, show bool, d float32) fyne.CanvasObject {
	if !show {
		return o
	}
	dot := canvas.NewCircle(col(colorOnSurfaceVar))
	dot.StrokeColor = col(colorRail)
	dot.StrokeWidth = 2
	return container.New(ballLayout{d, true}, o, dot)
}

// ballLayout sizes the first object to fill and pins the second to a corner:
// bottom-right when bottom, otherwise top-right.
type ballLayout struct {
	d      float32
	bottom bool
}

func (b ballLayout) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Resize(s)
	objs[0].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSquareSize(b.d))
	y := float32(-3)
	if b.bottom {
		y = s.Height - b.d + 3
	}
	objs[1].Move(fyne.NewPos(s.Width-b.d+3, y))
}
func (b ballLayout) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func small(s string, c color.Color) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize = 12
	return t
}

// firstPrefixMatch returns the first option that has typed as a
// case-insensitive prefix and is strictly longer (so there is something to
// complete), or "" when nothing matches.
func firstPrefixMatch(options []string, typed string) string {
	if typed == "" {
		return ""
	}
	lower := strings.ToLower(typed)
	n := len([]rune(typed))
	for _, o := range options {
		if len([]rune(o)) > n && strings.HasPrefix(strings.ToLower(o), lower) {
			return o
		}
	}
	return ""
}

// completionEntry is a single-line entry that fills in the rest of the first
// matching option as you type. Enter (or → / End at the end of what you typed)
// accepts the suggestion, snapping to the option's exact spelling. The
// suggestion is only ever a transient tail of the text: Committed returns just
// what the user typed, so an unaccepted suggestion never leaks into a new name.
type completionEntry struct {
	widget.Entry
	options   []string
	suffixLen int    // trailing runes of Text that are the current suggestion
	onSubmit  func() // called on Enter, to add the feed without clicking the button
}

func newCompletionEntry(options []string) *completionEntry {
	e := &completionEntry{options: options}
	e.ExtendBaseWidget(e)
	return e
}

// Committed is the text the user actually typed, without any suggested tail.
func (e *completionEntry) Committed() string {
	r := []rune(e.Text)
	if e.suffixLen > 0 && e.suffixLen <= len(r) {
		return string(r[:len(r)-e.suffixLen])
	}
	return e.Text
}

// stripSuffix removes the current suggestion tail, leaving only typed text.
func (e *completionEntry) stripSuffix() {
	if e.suffixLen == 0 {
		return
	}
	r := []rune(e.Text)
	if e.suffixLen <= len(r) {
		col := e.CursorColumn
		e.SetText(string(r[:len(r)-e.suffixLen]))
		if col <= len(r)-e.suffixLen {
			e.CursorRow, e.CursorColumn = 0, col
		}
	}
	e.suffixLen = 0
}

// addSuffix appends the completion for the current (typed) text, if any,
// keeping the cursor at the end of what the user typed.
func (e *completionEntry) addSuffix() {
	m := firstPrefixMatch(e.options, e.Text)
	if m == "" {
		e.suffixLen = 0
		return
	}
	typed := []rune(e.Text)
	full := []rune(m)
	col := e.CursorColumn
	e.suffixLen = len(full) - len(typed)
	e.SetText(e.Text + string(full[len(typed):]))
	e.CursorRow, e.CursorColumn = 0, col
	e.Refresh()
}

// accept snaps the text to the suggested option's exact spelling, if a
// suggestion is showing; it reports whether it did.
func (e *completionEntry) accept() bool {
	if e.suffixLen == 0 {
		return false
	}
	committed := e.Committed()
	e.suffixLen = 0
	if m := firstPrefixMatch(e.options, committed); m != "" {
		e.SetText(m)
	}
	e.CursorRow, e.CursorColumn = 0, len([]rune(e.Text))
	e.Refresh()
	return true
}

func (e *completionEntry) TypedRune(r rune) {
	e.stripSuffix()
	e.Entry.TypedRune(r)
	e.addSuffix()
}

// AcceptsTab makes Tab complete the current suggestion in place (the window
// would otherwise steal Tab for focus traversal). When there is nothing to
// complete, Tab falls through to normal focus movement to the next field.
func (e *completionEntry) AcceptsTab() bool { return e.suffixLen > 0 }

func (e *completionEntry) TypedKey(k *fyne.KeyEvent) {
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		// Enter adds the feed. It submits what was typed, not an unaccepted
		// suggestion, so a new category that is a prefix of an existing one
		// (e.g. "Tech" when "Technology" exists) is kept as typed. Use Tab to
		// take the suggestion.
		e.stripSuffix()
		if e.onSubmit != nil {
			e.onSubmit()
		}
		return
	case fyne.KeyTab:
		e.accept() // only reached when a suggestion is showing (see AcceptsTab)
		return
	case fyne.KeyRight, fyne.KeyEnd:
		if e.CursorColumn >= len([]rune(e.Committed())) && e.accept() {
			return
		}
	case fyne.KeyBackspace, fyne.KeyDelete:
		e.stripSuffix()
		e.Entry.TypedKey(k)
		e.addSuffix()
		return
	case fyne.KeyLeft, fyne.KeyHome, fyne.KeyUp, fyne.KeyDown:
		e.stripSuffix()
		e.Entry.TypedKey(k)
		return
	}
	e.stripSuffix()
	e.Entry.TypedKey(k)
	e.addSuffix()
}

// FocusLost drops an unaccepted suggestion, so a field left by tabbing or
// clicking away shows only what the user typed.
func (e *completionEntry) FocusLost() {
	e.stripSuffix()
	e.Entry.FocusLost()
}
