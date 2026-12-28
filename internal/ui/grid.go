package ui

import (
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/store"
)

// cardGrid is the card-grid view: the scrolling grid of Cards, its header
// (title, unread count, the unread-only filter and the mark-all-read / refresh
// buttons), keyboard navigation with a focus ring, and the unread-only filter.
// The App decides *which* posts to show (selection → store query) and hands them
// to show; the grid owns *how* they are displayed, filtered and navigated. It
// keeps the full set it was given (all) and derives the visible slice (items)
// from the filter, so toggling the filter needs no store round-trip.
type cardGrid struct {
	view      fyne.CanvasObject // header + grid, swapped into App.main
	wrap      *widget.GridWrap
	title     *widget.Label
	count     *canvas.Text
	unreadBtn *widget.Button

	all     []*store.Item // everything the App passed, before filtering
	items   []*store.Item // currently visible (after the unread-only filter)
	errNote string        // optional status-line suffix, e.g. "couldn't refresh"

	cursor     int  // keyboard-focused card index into items (-1 = none)
	unreadOnly bool // when set, read posts are hidden

	act gridActions
	now func() time.Time
}

// gridActions is the grid's interface to the rest of the app: open a card, or
// handle the header's mark-all-read / refresh buttons. The unread-only filter is
// the grid's own, so it is not here.
type gridActions struct {
	open        func(*store.Item)
	markAllRead func()
	refresh     func()
}

// newGrid builds the grid view wired to act. now supplies the current time for
// card timestamps (read live, so a test can swap App.Now after construction).
func newGrid(act gridActions, now func() time.Time) *cardGrid {
	g := &cardGrid{act: act, now: now, cursor: -1}
	g.title = widget.NewLabelWithStyle("All feeds", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	g.title.SizeName = theme.SizeNameSubHeadingText
	g.count = small("", col(colorOnSurfaceVar))
	g.wrap = widget.NewGridWrap(
		func() int { return len(g.items) },
		func() fyne.CanvasObject {
			r := canvas.NewRectangle(theme.Color(theme.ColorNameBackground))
			r.SetMinSize(fyne.NewSize(cardW, cardH)) // GridWrap sizes every cell from the template
			return container.NewStack(r)
		},
		func(i widget.GridWrapItemID, o fyne.CanvasObject) {
			box := o.(*fyne.Container)
			box.Objects = []fyne.CanvasObject{box.Objects[0], g.card(g.items[i], i == g.cursor)}
			box.Refresh()
		})
	g.wrap.OnSelected = func(i widget.GridWrapItemID) {
		g.wrap.UnselectAll()
		g.openAt(i)
	}
	refresh := widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), g.act.refresh)
	refresh.Importance = widget.LowImportance
	markRead := widget.NewButtonWithIcon("", theme.ConfirmIcon(), g.act.markAllRead)
	markRead.Importance = widget.LowImportance
	g.unreadBtn = widget.NewButtonWithIcon("", theme.VisibilityOffIcon(), g.toggleUnreadOnly)
	g.unreadBtn.Importance = widget.LowImportance
	header := container.NewHBox(g.title, container.NewCenter(g.count), layout.NewSpacer(), g.unreadBtn, markRead, refresh)
	g.view = container.NewBorder(container.NewPadded(header), nil, nil, nil, g.wrap)
	return g
}

// show renders items under title. errNote, when non-empty, is appended to the
// status line. The grid keeps the full set and re-derives the visible slice, so
// the unread count always totals the unfiltered posts.
func (g *cardGrid) show(items []*store.Item, title, errNote string) {
	g.all = items
	g.errNote = errNote
	g.title.SetText(title)
	g.render()
}

// render recomputes the visible slice from the full set and the filter, rebuilds
// the status line, and refreshes the grid.
func (g *cardGrid) render() {
	unread := 0
	for _, it := range g.all {
		if !it.Read {
			unread++
		}
	}
	if g.unreadOnly { // hide already-read posts (the count still totals them)
		vis := make([]*store.Item, 0, len(g.all))
		for _, it := range g.all {
			if !it.Read {
				vis = append(vis, it)
			}
		}
		g.items = vis
	} else {
		g.items = g.all
	}
	if g.cursor >= len(g.items) { // keep the keyboard focus ring in range
		g.cursor = len(g.items) - 1
	}
	status := strconv.Itoa(unread) + " unread"
	if g.unreadOnly {
		status += "  ·  unread only"
	}
	if g.errNote != "" {
		status += "  ·  " + g.errNote // quiet, no alarm colour (see the rail dot)
	}
	g.count.Text = status
	g.count.Refresh()
	g.syncUnreadBtn()
	g.wrap.Refresh()
}

// syncUnreadBtn reflects the filter state on its toolbar button.
func (g *cardGrid) syncUnreadBtn() {
	if g.unreadBtn == nil {
		return
	}
	if g.unreadOnly {
		g.unreadBtn.SetIcon(theme.VisibilityIcon())
		g.unreadBtn.Importance = widget.MediumImportance
	} else {
		g.unreadBtn.SetIcon(theme.VisibilityOffIcon())
		g.unreadBtn.Importance = widget.LowImportance
	}
	g.unreadBtn.Refresh()
}

// toggleUnreadOnly flips the unread-only grid filter.
func (g *cardGrid) toggleUnreadOnly() {
	g.unreadOnly = !g.unreadOnly
	g.cursor = -1
	g.render()
	g.scrollTop()
}

func (g *cardGrid) scrollTop() { g.wrap.ScrollToTop() }

// onKey drives keyboard navigation while the grid is showing.
func (g *cardGrid) onKey(k *fyne.KeyEvent) {
	switch k.Name {
	case fyne.KeyEscape:
		g.moveCursor(-1, true) // clear the focus ring
	case fyne.KeyRight:
		g.moveCursor(1, false)
	case fyne.KeyLeft:
		g.moveCursor(-1, false)
	case fyne.KeyDown:
		g.moveCursor(g.columns(), false)
	case fyne.KeyUp:
		g.moveCursor(-g.columns(), false)
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		if g.cursor >= 0 && g.cursor < len(g.items) {
			g.openAt(g.cursor)
		}
	}
}

// columns estimates how many cards sit in a row, for up/down navigation.
func (g *cardGrid) columns() int {
	w := g.wrap.Size().Width
	cell := float32(cardW) + theme.Padding()
	if n := int(w / cell); n > 1 {
		return n
	}
	return 1
}

// moveCursor shifts the keyboard focus ring by delta cards (or, when absolute,
// sets it to delta) and scrolls it into view.
func (g *cardGrid) moveCursor(delta int, absolute bool) {
	if len(g.items) == 0 {
		return
	}
	old := g.cursor
	next := delta
	if !absolute {
		if old < 0 {
			next = 0 // first key press focuses the first card
		} else {
			next = old + delta
		}
	}
	if next < -1 {
		next = 0
	}
	if next >= len(g.items) {
		next = len(g.items) - 1
	}
	if next == old {
		return
	}
	g.cursor = next
	if old >= 0 && old < len(g.items) {
		g.wrap.RefreshItem(old)
	}
	if next >= 0 {
		g.wrap.RefreshItem(next)
		g.wrap.ScrollTo(next)
	}
}

// openAt opens the item at index i and keeps the keyboard focus on it.
func (g *cardGrid) openAt(i int) {
	if i < 0 || i >= len(g.items) {
		return
	}
	g.cursor = i
	g.act.open(g.items[i])
}

// card renders one post as a Material 3 outlined card; focused draws the
// keyboard focus ring.
func (g *cardGrid) card(it *store.Item, focused bool) fyne.CanvasObject {
	f := it.Feed
	meta := container.NewHBox(FeedIcon(f, 22), container.NewCenter(small(f.Title, theme.Color(theme.ColorNameForeground))),
		container.NewCenter(small("·  "+ago(g.now(), it.When()), col(colorOnSurfaceVar))))
	if !it.Read {
		meta.Add(container.NewCenter(fixed(canvas.NewCircle(col(colorNewBall)), fyne.NewSquareSize(7))))
	}
	title := widget.NewLabel(it.Title)
	title.Wrapping = fyne.TextWrapWord
	title.TextStyle.Bold = true
	title.SizeName = sizeCardTitle
	if it.Read {
		title.Importance = widget.LowImportance
	}
	ex := widget.NewRichText(&widget.TextSegment{Text: it.Excerpt, Style: widget.RichTextStyle{
		ColorName: theme.ColorNameForeground, SizeName: sizeCardBody,
	}})
	ex.Wrapping = fyne.TextWrapWord
	ex.Truncation = fyne.TextTruncateEllipsis
	body := container.NewBorder(container.NewVBox(meta, title), nil, nil, nil,
		container.NewThemeOverride(ex, cardBodyTheme))
	bg := roundRect(col(colorCard), 12) // Material 3 outlined card
	bg.StrokeColor = col(colorOutlineVariant)
	bg.StrokeWidth = 1
	if focused { // keyboard focus ring (same accent as the rail selection)
		bg.StrokeColor = col(theme.ColorNamePrimary)
		bg.StrokeWidth = 2
	}
	return container.NewPadded(container.NewStack(bg, container.NewPadded(body)))
}
