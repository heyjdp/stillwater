package ui

import (
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/store"
)

// rail is the left-hand icon rail: the "All feeds"/＋ row, one section per
// category, and drag-to-recategorise. It owns its own widgets and all the drag
// state, so that state lives in one place instead of across ten App fields. The
// App reaches it through railActions (what a tap or a drop should do) and a
// single build call; geometry hit-testing still goes through the live Fyne
// driver, so that part stays UI-coupled by nature.
type rail struct {
	box   *fyne.Container   // the scrolling column of tiles
	wrap  fyne.CanvasObject // the rail column, for bounding a drop
	layer *fyne.Container   // floats the dragged ghost icon over everything

	sections []railSection
	drag     dragState
	act      railActions
}

// dragState is the live drag-to-recategorise gesture, empty when nothing drags.
type dragState struct {
	feed  *store.Feed
	ghost fyne.CanvasObject
	pos   fyne.Position
	over  string // category currently highlighted as the drop target
}

// railSection records a category header so a dragged feed can be dropped onto it.
type railSection struct {
	name   string            // display category name
	anchor fyne.CanvasObject // the header, for absolute-position hit-testing
	label  *canvas.Text      // the header text, recoloured to flag the drop target
}

// railActions is the rail's interface to the rest of the app: what to do when a
// tile or heading is tapped, right-clicked, or a feed is dropped on a category.
type railActions struct {
	selectFeed   func(*store.Feed) // nil feed = the "All feeds" tile
	selectCat    func(string)      // a category heading was tapped
	feedMenu     func(*store.Feed, *fyne.PointEvent)
	categoryMenu func(string, *fyne.PointEvent) // not offered for Uncategorised
	move         func(f *store.Feed, target string)
	missedDrop   func() // a drop that hit no category; repaint any highlight
	addFeed      func() // the ＋ button
}

// newRail builds an empty rail wired to act. Call region once to place it, and
// build whenever the feeds or the selection change.
func newRail(act railActions) *rail {
	return &rail{
		box:   container.NewVBox(),
		layer: container.NewWithoutLayout(),
		act:   act,
	}
}

// region wraps the rail column with its background and the drag layer and lays
// it beside main, returning the whole window body.
func (r *rail) region(main fyne.CanvasObject) fyne.CanvasObject {
	railBg := canvas.NewRectangle(col(colorRail))
	r.wrap = container.NewStack(railBg, container.NewVScroll(container.NewPadded(r.box)))
	base := container.NewBorder(nil, nil, r.wrap, nil, main)
	// The drag layer sits on top of everything so the dragged icon floats over
	// the rail; it is empty (and so transparent to input) except mid-drag.
	return container.NewStack(base, r.layer)
}

// build (re)draws the rail for the given category groups and current selection.
func (r *rail) build(groups []store.Group, baseline time.Time, selFeed *store.Feed, selCat string) {
	all := r.tile(nil, r.allTile(selFeed == nil && selCat == ""), false, selFeed)
	plus := newTap(fixed(container.NewStack(roundRect(col(colorSecondaryCont), 12), container.NewCenter(widget.NewIcon(theme.NewColoredResource(theme.ContentAddIcon(), colorOnSecondaryCont)))), fyne.NewSquareSize(iconSize)), r.act.addFeed)
	objs := []fyne.CanvasObject{container.NewGridWithColumns(2, all, container.NewPadded(plus))}
	r.sections = r.sections[:0]
	for _, g := range groups {
		selected := selCat == g.Category
		h := small(strings.ToUpper(g.Category), col(colorOnSurfaceVar))
		h.TextSize = 10
		h.TextStyle.Bold = true
		// The selected category reads as a Material 3 "active" chip: a soft
		// secondary-container pill with on-container text.
		var headerContent fyne.CanvasObject = container.NewPadded(h)
		if selected {
			h.Color = col(colorOnSecondaryCont)
			pill := roundRect(col(colorSecondaryCont), 8)
			headerContent = container.NewStack(pill, container.NewPadded(h))
		}
		// The header is clickable: it fills the grid with every feed in the
		// category. Right-click / two-finger tap renames the category (not
		// Uncategorised, which is the absence of one).
		cat := g.Category
		header := newTap(headerContent, func() { r.act.selectCat(cat) })
		if cat != store.Uncategorised {
			header.onSecondary = func(e *fyne.PointEvent) { r.act.categoryMenu(cat, e) }
		}
		r.sections = append(r.sections, railSection{name: cat, anchor: header, label: h})
		tiles := make([]fyne.CanvasObject, 0, len(g.Feeds))
		for _, f := range g.Feeds {
			// Blue ball: new posts since the last visit, or any unread post.
			ball := f.HasNew(baseline) || f.HasUnread()
			tiles = append(tiles, r.tile(f, FeedIcon(f, iconSize), ball, selFeed))
		}
		for len(tiles)%2 != 0 {
			tiles = append(tiles, layout.NewSpacer())
		}
		objs = append(objs, header, container.NewGridWithColumns(2, tiles...))
	}
	r.box.Objects = objs
	r.box.Refresh()
}

// allTile is the "All feeds" button. Like a Material 3 navigation rail, it
// carries the active-indicator colour (primary-container) when all feeds are
// showing, and the quieter action colour (secondary-container) otherwise.
func (r *rail) allTile(active bool) fyne.CanvasObject {
	bgCol, fg := colorSecondaryCont, colorOnSecondaryCont
	if active {
		bgCol, fg = colorPrimaryCont, colorOnPrimaryCont
	}
	grid := widget.NewIcon(theme.NewColoredResource(theme.GridIcon(), fg))
	return fixed(container.NewStack(roundRect(col(bgCol), 12), container.NewCenter(grid)), fyne.NewSquareSize(iconSize))
}

// tile is one rail icon: the "All feeds" tile when f is nil, otherwise a feed
// icon with its unread/error dots, a context menu, and drag-to-recategorise.
// selFeed is the currently selected feed, so the tile can paint its active pill.
func (r *rail) tile(f *store.Feed, icon fyne.CanvasObject, ball bool, selFeed *store.Feed) fyne.CanvasObject {
	// Material 3 active indicator: a filled primary-container pill behind the
	// selected feed's icon, rather than a thin ring. (The All tile paints its
	// own active state in allTile.)
	bg := canvas.NewRectangle(nil)
	bg.CornerRadius = 13
	if f != nil && selFeed == f {
		bg.FillColor = col(colorPrimaryCont)
	}
	mark := cornerBall(icon, ball, 12)
	if f != nil {
		mark = errorMark(mark, f.LastError != "", 10) // muted dot when last refresh failed
	}
	t := container.NewStack(bg, container.NewPadded(mark))
	tile := newTap(t, func() { r.act.selectFeed(f) })
	if f != nil { // real feed tiles also get a context menu and drag-to-recategorise
		tile.onSecondary = func(e *fyne.PointEvent) { r.act.feedMenu(f, e) }
		tile.onDragged = func(e *fyne.DragEvent) { r.dragTo(f, e) }
		tile.onDragEnd = r.drop
	}
	return tile
}

// dragTo is called repeatedly while a rail feed is dragged. It floats a ghost
// icon under the pointer and highlights the category it would drop into.
func (r *rail) dragTo(f *store.Feed, e *fyne.DragEvent) {
	if r.drag.feed == nil { // first event of this drag
		r.drag.feed = f
		ghost := FeedIcon(f, iconSize)
		ghost.Resize(fyne.NewSquareSize(iconSize))
		r.drag.ghost = ghost
		r.layer.Objects = []fyne.CanvasObject{ghost}
	}
	r.drag.pos = e.AbsolutePosition
	r.drag.ghost.Move(fyne.NewPos(e.AbsolutePosition.X-iconSize/2, e.AbsolutePosition.Y-iconSize/2))
	r.layer.Refresh()
	r.highlight(e.AbsolutePosition)
}

// drop ends a drag: it moves the feed to the category under the pointer (if
// any) and clears the drag visuals.
func (r *rail) drop() {
	f, pos := r.drag.feed, r.drag.pos
	r.drag = dragState{}
	r.layer.Objects = nil
	r.layer.Refresh()
	if f == nil {
		r.act.missedDrop() // repaint headers whose highlight we changed
		return
	}
	if target, ok := r.sectionAt(pos); ok {
		r.act.move(f, target)
	} else {
		r.act.missedDrop()
	}
}

// highlight recolours the header of the category under the pointer.
func (r *rail) highlight(pos fyne.Position) {
	target, _ := r.sectionAt(pos)
	if target == r.drag.over {
		return
	}
	r.drag.over = target
	for _, s := range r.sections {
		if s.name == target {
			s.label.Color = col(theme.ColorNamePrimary)
		} else {
			s.label.Color = col(colorOnSurfaceVar)
		}
		s.label.Refresh()
	}
}

// sectionAt returns the display category whose rail section contains pos: the
// lowest header at or above pos, as long as pos is within the rail column.
func (r *rail) sectionAt(pos fyne.Position) (string, bool) {
	d := fyne.CurrentApp().Driver()
	if r.wrap != nil {
		x := d.AbsolutePositionForObject(r.wrap).X
		if pos.X < x || pos.X > x+r.wrap.Size().Width {
			return "", false
		}
	}
	best, bestY := "", float32(-1)
	for _, s := range r.sections {
		top := d.AbsolutePositionForObject(s.anchor).Y
		if pos.Y >= top && top > bestY {
			best, bestY = s.name, top
		}
	}
	return best, bestY >= 0
}
