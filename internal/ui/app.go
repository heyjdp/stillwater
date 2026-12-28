// Package ui is the rail + card grid reader.
package ui

import (
	"context"
	"errors"
	"image/color"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/feedsfile"
	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/reader"
	"github.com/heyjdp/stillwater/internal/refresh"
	"github.com/heyjdp/stillwater/internal/store"
	"github.com/heyjdp/stillwater/internal/subscribe"
)

const (
	iconSize     = 44
	cardW, cardH = 380, 340
	readerWidth  = 760
	refreshEvery = 30 * time.Minute
	staleAfter   = 10 * time.Minute

	// opmlMaxBytes bounds how much of a chosen OPML file we read on import.
	opmlMaxBytes = 10 << 20
)

// App wires the store, the network client and the window together.
type App struct {
	Win    fyne.Window
	Store  *store.Store
	Client *fetch.Client
	Now    func() time.Time

	// Baseline is when the app was last opened or brought to the foreground;
	// feeds with items first seen after it get the blue ball.
	Baseline time.Time

	// Feeds, when set, is the portable feeds file (feeds.json) rewritten whenever
	// the subscription set changes, for dotfiles export. Nil disables it — the
	// default, so tests do no file I/O.
	Feeds *feedsfile.File

	// Version is the build's version (main.version, via -ldflags), shown in the
	// About dialog. Empty reads as "dev".
	Version string

	sel  selection // what the grid shows: all feeds, one feed, or one category
	rail *rail
	grid *cardGrid
	main *fyne.Container // swaps between the grid view and the reader
	busy sync.Mutex

	stopTick chan struct{} // closes to stop the periodic-refresh goroutine
	stopOnce sync.Once

	reader       *reader.Reader
	readerMu     sync.Mutex         // guards readerCancel
	readerCancel context.CancelFunc // stops the current reader's background image loads
}

// New builds the UI. Call Start to hook lifecycle events and begin refreshing.
func New(w fyne.Window, s *store.Store, c *fetch.Client) *App {
	u := &App{Win: w, Store: s, Client: c, Now: time.Now}
	u.reader = reader.New(c, c.Cache())
	u.rail = newRail(railActions{
		selectFeed:   u.SelectFeed,
		selectCat:    u.SelectCategory,
		feedMenu:     u.showFeedMenu,
		categoryMenu: u.showCategoryMenu,
		move:         u.MoveFeed,
		missedDrop:   u.Reload,
		addFeed:      u.ShowAddDialog,
	})
	u.enterActive()
	u.build()
	return u
}

// enterActive marks the app active now and sets the new-items Baseline to the
// previous active moment, so the blue ball shows what arrived while the user
// was away. Called on launch and on each foreground.
func (u *App) enterActive() {
	u.Baseline = u.Store.LastActive
	u.recordActive()
}

// recordActive persists that the user was active up to now, so the next
// launch's Baseline is accurate. Called on launch, foreground, on leaving the
// foreground and on stop.
func (u *App) recordActive() {
	u.Store.LastActive = u.Now()
	_ = u.Store.Save()
}

// Content is the window content.
func (u *App) Content() fyne.CanvasObject {
	return u.rail.region(u.main)
}

func (u *App) build() {
	u.grid = newGrid(gridActions{
		open:        u.Open,
		markAllRead: u.MarkAllRead,
		refresh:     func() { u.RefreshAll(true) },
	}, func() time.Time { return u.Now() })
	u.main = container.NewStack(u.grid.view)
	u.Win.Canvas().SetOnTypedKey(u.onKey)
	u.installMenu()
	u.Reload()
}

// inGrid reports whether the grid (not the reader) is showing.
func (u *App) inGrid() bool {
	return len(u.main.Objects) == 1 && u.main.Objects[0] == u.grid.view
}

// onKey routes keys: the grid handles card navigation while it shows; the reader
// treats Escape/Backspace as "back to the grid".
func (u *App) onKey(k *fyne.KeyEvent) {
	if !u.inGrid() {
		if k.Name == fyne.KeyEscape || k.Name == fyne.KeyBackspace {
			u.showGrid()
		}
		return
	}
	u.grid.onKey(k)
}

// installMenu adds the main menu: a Feeds menu (Add Feed ⌘N, Refresh ⌘R, OPML
// import/export) and a Help menu (About, Report a Bug). On macOS Fyne also
// supplies the application menu (Quit) itself, and promotes the item named
// exactly "About" into it as "About Stillwater" (replacing the stock panel).
func (u *App) installMenu() {
	add := fyne.NewMenuItem("Add Feed…", u.ShowAddDialog)
	add.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierShortcutDefault}
	refresh := fyne.NewMenuItem("Refresh", func() { u.RefreshAll(true) })
	refresh.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierShortcutDefault}
	importOPML := fyne.NewMenuItem("Import OPML…", u.ImportOPML)
	exportOPML := fyne.NewMenuItem("Export OPML…", u.ExportOPML)
	about := fyne.NewMenuItem("About", u.showAbout)
	reportBug := fyne.NewMenuItem("Report a Bug…", func() { u.openURL(issueURL(u.aboutDetails().String())) })
	u.Win.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("Feeds", add, refresh, fyne.NewMenuItemSeparator(), importOPML, exportOPML),
		fyne.NewMenu("Help", about, reportBug),
	))
}

// syncFeedsFile rewrites the portable feeds file (if one is configured) after
// the subscription set changes, so a dotfiles copy stays current. Failures are
// logged, not fatal: the export is a convenience, not the source of truth.
func (u *App) syncFeedsFile() {
	if u.Feeds == nil {
		return
	}
	if err := u.Feeds.Save(u.Store); err != nil {
		fyne.LogError("could not write the feeds file", err)
	}
}

// Start hooks foreground/background events and starts periodic refreshes.
func (u *App) Start(a fyne.App) {
	u.syncFeedsFile()
	lc := a.Lifecycle()
	lc.SetOnEnteredForeground(func() {
		u.enterActive()
		u.Reload()
		u.RefreshAll(false)
	})
	lc.SetOnExitedForeground(func() {
		u.recordActive()
		u.saveWindowSize()
	})
	lc.SetOnStopped(func() {
		u.recordActive()
		u.saveWindowSize()
		u.stopOnce.Do(func() { close(u.stopTick) })
	})
	// Follow a live OS light/dark switch: rebuild the content so the colours
	// resolved at build time (col(...), rail/card backgrounds) are refreshed.
	a.Settings().AddListener(func(fyne.Settings) {
		fyne.Do(func() {
			u.Win.SetContent(u.Content())
			u.Reload()
		})
	})
	u.RefreshAll(true)
	u.stopTick = make(chan struct{})
	go func() {
		ticker := time.NewTicker(refreshEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				fyne.Do(func() { u.RefreshAll(true) })
			case <-u.stopTick:
				return
			}
		}
	}()
}

// pref* key the window size persisted between launches.
const (
	prefWinW = "window_width"
	prefWinH = "window_height"
)

// saveWindowSize records the current window size so the next launch reopens at
// it. Degenerate sizes (e.g. during teardown) are ignored.
func (u *App) saveWindowSize() {
	s := u.Win.Canvas().Size()
	if s.Width < 400 || s.Height < 300 {
		return
	}
	p := fyne.CurrentApp().Preferences()
	p.SetFloat(prefWinW, float64(s.Width))
	p.SetFloat(prefWinH, float64(s.Height))
}

// RestoreWindowSize sizes the window to the last saved size, or the given
// default on first launch. Call it before showing the window.
func (u *App) RestoreWindowSize(defaultW, defaultH float32) {
	p := fyne.CurrentApp().Preferences()
	w := float32(p.FloatWithFallback(prefWinW, float64(defaultW)))
	h := float32(p.FloatWithFallback(prefWinH, float64(defaultH)))
	u.Win.Resize(fyne.NewSize(w, h))
}

// Reload rebuilds the rail and the grid from the store.
func (u *App) Reload() {
	// The selection decides which posts to show and the title (and repairs a
	// category that has lost its last feed); the grid owns how they are
	// displayed, filtered and navigated. resolve runs before buildRail so the
	// rail reflects any such repair.
	items, title := u.sel.resolve(u.Store)
	u.buildRail()
	u.grid.show(items, title, u.sel.errNote())
}

// buildRail redraws the rail for the current feeds and selection.
func (u *App) buildRail() {
	u.rail.build(u.Store.Ordered(u.Now()), u.Baseline, u.sel.feed, u.sel.cat)
}

// MoveFeed reassigns a feed to the given display category ("Uncategorised" or a
// real name), persists, and reloads. It is a no-op if the category is unchanged.
func (u *App) MoveFeed(f *store.Feed, displayCat string) {
	if f == nil || store.CategoryName(f.Category) == displayCat {
		u.Reload() // still repaint any drag highlight
		return
	}
	cat := displayCat
	if displayCat == store.Uncategorised {
		cat = "" // the store keeps Uncategorised as an empty category
	}
	f.Category = cat
	_ = u.Store.Save()
	u.syncFeedsFile()
	u.Reload()
}

// showFeedMenu pops up the context menu for a rail feed. A feed's name is a
// first-class label (it shows on the feed's cards and the reader header), so it
// is not renamed here; a feed's category is changed by dragging it. Only
// removal — which has no other gesture — lives on the icon.
func (u *App) showFeedMenu(f *store.Feed, e *fyne.PointEvent) {
	remove := fyne.NewMenuItem("Remove feed", func() { u.confirmRemoveFeed(f) })
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", remove), u.Win.Canvas(), e.AbsolutePosition)
}

// showCategoryMenu pops up the context menu for a rail category heading — the
// natural home for renaming a category (it renames the grouping, not a feed).
func (u *App) showCategoryMenu(cat string, e *fyne.PointEvent) {
	rename := fyne.NewMenuItem("Rename category…", func() { u.showRenameCategory(cat) })
	widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", rename), u.Win.Canvas(), e.AbsolutePosition)
}

// showRenameCategory asks for a new name for a category.
func (u *App) showRenameCategory(cat string) {
	e := widget.NewEntry()
	e.SetText(cat)
	dialog.ShowForm("Rename category", "Rename", "Cancel",
		[]*widget.FormItem{widget.NewFormItem("Category", e)},
		func(ok bool) {
			if ok {
				u.RenameCategory(cat, e.Text)
			}
		}, u.Win)
}

// RenameCategory moves every feed in the display category `from` to the new
// name `to` and persists. A no-op if `to` is blank or unchanged.
func (u *App) RenameCategory(from, to string) {
	to = strings.TrimSpace(to)
	if to == "" || to == from || u.Store.RenameCategory(from, to) == 0 {
		return
	}
	u.sel.categoryRenamed(from, to)
	_ = u.Store.Save()
	u.syncFeedsFile()
	u.Reload()
}

// confirmRemoveFeed asks before removing, since it drops the feed's cards and
// stops fetching from it.
func (u *App) confirmRemoveFeed(f *store.Feed) {
	dialog.ShowConfirm("Remove feed",
		"Remove "+f.Title+"?\n\nIts cards will no longer appear and Stillwater will stop fetching new posts from it.",
		func(ok bool) {
			if ok {
				u.RemoveFeed(f)
			}
		}, u.Win)
}

// RemoveFeed unsubscribes from a feed and refreshes the UI. If it was the
// selected feed, the view returns to all feeds.
func (u *App) RemoveFeed(f *store.Feed) {
	if f == nil || !u.Store.Remove(f.URL) {
		return
	}
	u.sel.feedRemoved(f)
	_ = u.Store.Save()
	u.syncFeedsFile()
	u.Reload()
	u.showGrid()
}

// SelectFeed filters the grid to one feed (nil = all) and clears its ball.
func (u *App) SelectFeed(f *store.Feed) {
	u.sel.selectFeed(f)
	if f != nil {
		f.LastViewed = u.Now()
		_ = u.Store.Save()
	}
	u.Reload()
	u.grid.scrollTop()
	u.showGrid()
}

// MarkAllRead marks every post in the current view as read, clearing the rail's
// blue balls for those feeds. It acts on the whole selection (all feeds, a
// category, or one feed), whatever the unread-only filter is showing.
func (u *App) MarkAllRead() {
	changed := false
	for _, it := range u.grid.all {
		if !it.Read {
			it.Read = true
			changed = true
		}
	}
	if changed {
		_ = u.Store.Save()
	}
	u.Reload()
}

// SelectCategory fills the grid with every feed in a category (by display name).
func (u *App) SelectCategory(c string) {
	u.sel.selectCategory(c)
	u.Reload()
	u.grid.scrollTop()
	u.showGrid()
}

func (u *App) showGrid() {
	u.cancelReader() // stop any in-flight image loads from the reader we're leaving
	if u.inGrid() {
		return
	}
	u.main.Objects = []fyne.CanvasObject{u.grid.view}
	u.Reload() // picks up new rank order and read state
	u.main.Refresh()
}

// Open shows the reader for an item and records the open for ranking.
func (u *App) Open(it *store.Item) {
	u.Store.RecordOpen(it, u.Now())
	_ = u.Store.Save()
	loading := widget.NewProgressBarInfinite()
	page := container.NewVBox(loading)
	u.ShowReader(it, page)

	ctx, cancel := context.WithCancel(context.Background())
	u.setReaderCancel(cancel)
	go func() {
		defer cancel()
		art := u.reader.Load(ctx, it)
		fyne.Do(func() {
			loading.Stop()
			page.Objects = art.Blocks
			page.Refresh()
		})
		// Stream the images in, each refreshing only its own block, on the UI thread.
		u.reader.Stream(ctx, art, fyne.Do)
	}()
}

// setReaderCancel records the cancel func for the reader now loading, stopping
// any previous reader's background image loads first.
func (u *App) setReaderCancel(cancel context.CancelFunc) {
	u.readerMu.Lock()
	if u.readerCancel != nil {
		u.readerCancel()
	}
	u.readerCancel = cancel
	u.readerMu.Unlock()
}

// cancelReader stops the current reader's background image loads, if any.
func (u *App) cancelReader() {
	u.readerMu.Lock()
	if u.readerCancel != nil {
		u.readerCancel()
		u.readerCancel = nil
	}
	u.readerMu.Unlock()
}

// ShowReader swaps the grid for the reader view. page is the article column
// (built in Open); it is filled in once the article has loaded.
func (u *App) ShowReader(it *store.Item, page fyne.CanvasObject) {
	back := widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), u.showGrid)
	back.Importance = widget.LowImportance
	open := widget.NewButtonWithIcon("Open in browser", theme.ComputerIcon(), func() {
		if l, err := url.Parse(it.Link); err == nil {
			_ = fyne.CurrentApp().OpenURL(l)
		}
	})
	open.Importance = widget.LowImportance
	src := container.NewHBox(container.NewCenter(FeedIcon(it.Feed, 22)), container.NewCenter(small(it.Feed.Title+"  ·  "+ago(u.Now(), it.When()), col(colorOnSurfaceVar))))
	bar := container.NewHBox(back, layout.NewSpacer(), src, layout.NewSpacer(), open)
	// An empty bar of the same height and padding closes the page symmetrically,
	// so the end of the article gets the same breathing space as the top.
	foot := canvas.NewRectangle(color.Transparent)
	foot.SetMinSize(fyne.NewSize(0, bar.MinSize().Height))
	article := container.NewThemeOverride(container.New(maxWidth{readerWidth}, container.NewPadded(page)), readerTheme)
	u.main.Objects = []fyne.CanvasObject{container.NewBorder(container.NewPadded(bar), container.NewPadded(foot), nil, nil,
		container.NewVScroll(article))}
	u.main.Refresh()
}

// ShowAddDialog asks for a site or feed URL and a category (existing or new).
func (u *App) ShowAddDialog() {
	urlE := widget.NewEntry()
	urlE.SetPlaceHolder("https://example.com or its feed URL")
	urlE.Validator = func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New("enter a URL")
		}
		return nil
	}
	cat := newCompletionEntry(u.Store.Categories())
	cat.SetPlaceHolder("Pick one or type a new category")
	d := dialog.NewForm("Add a feed", "Add", "Cancel", []*widget.FormItem{
		widget.NewFormItem("Site or feed", urlE),
		widget.NewFormItem("Category", cat),
	}, func(ok bool) {
		if ok {
			u.AddFeed(urlE.Text, cat.Committed())
		}
	}, u.Win)
	// Enter in the category field adds the feed without a trip to the button,
	// as long as a URL has been entered; otherwise it bounces focus back to it.
	cat.onSubmit = func() {
		if strings.TrimSpace(urlE.Text) == "" {
			u.Win.Canvas().Focus(urlE)
			return
		}
		d.Hide()
		u.AddFeed(urlE.Text, cat.Committed())
	}
	d.Resize(fyne.NewSize(520, 240))
	d.Show()
	u.Win.Canvas().Focus(urlE)
}

// AddFeed discovers the feed and its icon in the background (see the subscribe
// module), then adds it to the store and selects it.
func (u *App) AddFeed(raw, category string) {
	bar := widget.NewProgressBarInfinite()
	wait := dialog.NewCustomWithoutButtons("Adding "+strings.TrimSpace(raw), bar, u.Win)
	wait.Show()
	go func() {
		res, err := subscribe.Do(context.Background(), u.Client, raw, category)
		fyne.Do(func() {
			wait.Hide()
			if err != nil {
				dialog.ShowError(err, u.Win)
				return
			}
			u.applySubscription(res)
		})
	}()
}

// applySubscription adds a discovered subscription to the store, persists it, and
// selects it. It must run on the UI thread, where store mutation is allowed.
func (u *App) applySubscription(res *subscribe.Result) {
	sf := u.Store.Add(res.Feed, u.Now())
	if sf != res.Feed && res.Feed.Category != "" {
		sf.Category = res.Feed.Category // adopt the chosen category for an existing feed
	}
	sf.Merge(res.Items, u.Now())
	_ = u.Store.Save()
	u.syncFeedsFile()
	u.SelectFeed(sf)
}

// ImportOPML asks for an .opml file and adds any feeds not already subscribed
// (matched by URL); existing feeds are left untouched. Items and icons for the
// new feeds are pulled by the refresh that follows.
func (u *App) ImportOPML() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		defer func() { _ = r.Close() }()
		data, err := io.ReadAll(io.LimitReader(r, opmlMaxBytes))
		if err != nil {
			dialog.ShowError(err, u.Win)
			return
		}
		subs, err := store.ParseOPML(data)
		if err != nil {
			dialog.ShowError(errors.New("couldn't read that OPML file: "+err.Error()), u.Win)
			return
		}
		added := u.Store.ImportSubscriptions(subs, u.Now())
		_ = u.Store.Save()
		u.syncFeedsFile()
		u.Reload()
		if added > 0 {
			u.RefreshAll(true)
		}
		msg := "Added " + strconv.Itoa(added) + " new feed"
		if added != 1 {
			msg += "s"
		}
		dialog.ShowInformation("Import OPML", msg+".", u.Win)
	}, u.Win)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".opml", ".xml"}))
	d.Show()
}

// ExportOPML writes the current subscriptions to an .opml file the user picks.
func (u *App) ExportOPML() {
	data, err := store.ExportOPML(u.Store.Subscriptions())
	if err != nil {
		dialog.ShowError(err, u.Win)
		return
	}
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil || w == nil {
			return
		}
		defer func() { _ = w.Close() }()
		if _, err := w.Write(data); err != nil {
			dialog.ShowError(err, u.Win)
		}
	}, u.Win)
	d.SetFileName("stillwater.opml")
	d.Show()
}

// RefreshAll re-fetches feeds (all, or only stale ones) four at a time.
func (u *App) RefreshAll(force bool) {
	if !u.busy.TryLock() {
		return
	}
	// Snapshot what to fetch on this (UI) thread so the refresh pass never reads
	// the single-threaded store.
	var targets []refresh.Target
	for _, f := range u.Store.Feeds {
		if force || u.Now().Sub(f.LastFetch) > staleAfter {
			targets = append(targets, refresh.Target{
				Feed: f, URL: f.URL, SiteURL: f.SiteURL,
				ETag: f.ETag, LastMod: f.LastModified, WantIcon: f.IconFile == "",
			})
		}
	}
	go func() {
		defer u.busy.Unlock()
		results := refresh.Run(context.Background(), u.Client, targets)
		fyne.Do(func() {
			for i := range results {
				u.applyRefresh(&results[i])
			}
			_ = u.Store.Save()
			if u.inGrid() {
				u.Reload()
			} else {
				u.buildRail()
			}
		})
	}()
}

// applyRefresh folds one refresh Result into its feed. It must run on the UI
// thread, where store mutation is allowed.
func (u *App) applyRefresh(r *refresh.Result) {
	switch r.Outcome {
	case refresh.Failed:
		r.Feed.LastError = r.Err.Error()
		r.Feed.LastErrorAt = u.Now()
	case refresh.Unchanged:
		r.Feed.LastFetch = u.Now() // nothing changed, but it's fresh
		r.Feed.LastError, r.Feed.LastErrorAt = "", time.Time{}
	case refresh.Updated:
		r.Feed.Merge(r.Items, u.Now())
		r.Feed.ETag, r.Feed.LastModified = r.ETag, r.LastMod
		r.Feed.LastError, r.Feed.LastErrorAt = "", time.Time{}
	}
	if r.Icon != "" {
		r.Feed.IconFile = r.Icon
	}
}

func ago(now, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m"
	case d < 24*time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h"
	case d < 30*24*time.Hour:
		return strconv.Itoa(int(d.Hours()/24)) + "d"
	default:
		return t.Format("2 Jan 2006")
	}
}
