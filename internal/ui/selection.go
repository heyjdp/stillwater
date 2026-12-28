package ui

import "github.com/heyjdp/stillwater/internal/store"

// selection is what the card grid currently shows: all feeds, one feed, or one
// category (by display name). It owns the {all | feed | category} state
// machine, the rule that keeps a selected category from outliving its last
// feed, and the mapping from that state to the store query, the grid title and
// the error note. The App holds one, mutates it through the small set of verbs
// below, and asks resolve for what to show; the three-way decision lives here,
// not inlined in Reload.
type selection struct {
	feed *store.Feed // non-nil: showing one feed
	cat  string      // non-empty (and feed == nil): showing one category, by display name
}

// all shows every feed.
func (s *selection) all() { s.feed, s.cat = nil, "" }

// selectFeed shows one feed (nil means all feeds).
func (s *selection) selectFeed(f *store.Feed) { s.feed, s.cat = f, "" }

// selectCategory shows one category, named by its rail display name.
func (s *selection) selectCategory(c string) { s.feed, s.cat = nil, c }

// feedRemoved returns to all feeds when the removed feed was the selected one.
func (s *selection) feedRemoved(f *store.Feed) {
	if s.feed == f {
		s.feed = nil
	}
}

// categoryRenamed follows a rename of the selected category to its new name.
func (s *selection) categoryRenamed(from, to string) {
	if s.cat == from {
		s.cat = store.CategoryName(to)
	}
}

// resolve returns the posts and title for the current selection, first
// repairing a selected category that has lost all its feeds (moved or removed)
// by falling back to all feeds — otherwise the grid would show an empty,
// titled-but-gone category.
func (s *selection) resolve(st *store.Store) (items []*store.Item, title string) {
	if s.cat != "" && !st.HasCategory(s.cat) {
		s.cat = ""
	}
	switch {
	case s.feed != nil:
		return st.Items(s.feed), s.feed.Title
	case s.cat != "":
		return st.ItemsForCategory(s.cat), s.cat
	default:
		return st.Items(nil), "All feeds"
	}
}

// errNote is the grid's header note for the current selection: a single feed
// that failed to refresh gets a quiet warning; nothing else does.
func (s *selection) errNote() string {
	if s.feed != nil && s.feed.LastError != "" {
		return "couldn't refresh"
	}
	return ""
}
