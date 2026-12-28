// Package store holds subscriptions, cached items and reading history, and
// persists them as one JSON file. It is not goroutine-safe: the UI mutates it
// only on the Fyne UI goroutine (results from background fetches arrive via fyne.Do).
package store

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	maxItemsPerFeed = 200
	maxOpenEvents   = 2000
	// HalfLife controls how quickly past opens stop counting towards a feed's rank.
	HalfLife = 14 * 24 * time.Hour
	// NewFeedBoost gives freshly added feeds a short-lived head start in the rail.
	newFeedBoost    = 1.0
	newFeedHalfLife = 3 * 24 * time.Hour
	// Uncategorised is the display name for feeds with no category; it sorts last.
	Uncategorised = "Uncategorised"
)

// Feed is one subscription.
type Feed struct {
	URL        string    `json:"url"`      // the feed document itself
	SiteURL    string    `json:"site_url"` // home page, used for the icon
	Title      string    `json:"title"`
	Category   string    `json:"category"`
	IconFile   string    `json:"icon_file,omitempty"` // cached site icon (PNG or SVG), "" if none
	Added      time.Time `json:"added"`
	LastViewed time.Time `json:"last_viewed"` // when the user last selected this feed in the rail
	LastFetch  time.Time `json:"last_fetch"`
	Items      []*Item   `json:"items"`

	// Conditional-GET validators from the last successful fetch, replayed as
	// If-None-Match / If-Modified-Since so an unchanged feed costs a cheap 304.
	ETag         string `json:"etag,omitempty"`
	LastModified string `json:"last_modified,omitempty"`

	// Last refresh error, transient (not persisted): a feed that failed to
	// refresh this run shows a quiet note; a restart starts clean.
	LastError   string    `json:"-"`
	LastErrorAt time.Time `json:"-"`
}

// Item is one post. Content keeps the feed's own HTML as a fallback when the page can't be fetched.
type Item struct {
	GUID      string    `json:"guid"`
	Title     string    `json:"title"`
	Link      string    `json:"link"`
	Published time.Time `json:"published"`
	FirstSeen time.Time `json:"first_seen"`
	Excerpt   string    `json:"excerpt"`
	Content   string    `json:"content,omitempty"`
	Read      bool      `json:"read"`

	Feed *Feed `json:"-"`
}

// When is the best available timestamp for sorting.
func (i *Item) When() time.Time {
	if !i.Published.IsZero() {
		return i.Published
	}
	return i.FirstSeen
}

// OpenEvent records that the user opened a post from a feed.
type OpenEvent struct {
	Feed string    `json:"feed"`
	At   time.Time `json:"at"`
}

// Store is everything the app persists.
type Store struct {
	Feeds      []*Feed     `json:"feeds"`
	Opens      []OpenEvent `json:"opens"`
	LastActive time.Time   `json:"last_active"` // last time the app was in the foreground

	path string
}

// Load reads dir/state.json, returning an empty store if it doesn't exist yet.
func Load(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "state.json")}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, err
	}
	for _, f := range s.Feeds {
		for _, it := range f.Items {
			it.Feed = f
		}
	}
	return s, nil
}

// Save writes the store atomically.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return writeFileAtomic(s.path, b)
}

// writeFileAtomic writes b to path via a temp file and a rename, so a crash
// mid-write never leaves a half-written file. The directory is created if
// needed; both are owner-only.
func writeFileAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// subscriptionsVersion is the schema version of the portable feeds file.
const subscriptionsVersion = 1

// FeedExport is one subscription in the portable feeds file: just the stable
// fields needed to recreate a feed, with no cached items, history or
// machine-local paths.
type FeedExport struct {
	URL      string `json:"url"`
	SiteURL  string `json:"site_url,omitempty"`
	Title    string `json:"title,omitempty"`
	Category string `json:"category,omitempty"`
}

// Subscriptions is the exportable list of feeds, suitable for version control
// (e.g. a dotfiles repo) and for recreating subscriptions on another machine.
// It deliberately excludes items, open history and timestamps so the file
// stays small and its diffs stay meaningful.
type Subscriptions struct {
	Version int          `json:"version"`
	Feeds   []FeedExport `json:"feeds"`
}

// Subscriptions returns the current feeds as a portable list in a stable,
// diff-friendly order (category A–Z with Uncategorised last, then title, then
// URL), independent of the learned rail order.
func (s *Store) Subscriptions() Subscriptions {
	subs := Subscriptions{Version: subscriptionsVersion, Feeds: make([]FeedExport, 0, len(s.Feeds))}
	for _, f := range s.Feeds {
		subs.Feeds = append(subs.Feeds, FeedExport{URL: f.URL, SiteURL: f.SiteURL, Title: f.Title, Category: f.Category})
	}
	sort.Slice(subs.Feeds, func(i, j int) bool {
		a, b := subs.Feeds[i], subs.Feeds[j]
		ca, cb := CategoryName(a.Category), CategoryName(b.Category)
		if ca != cb {
			if (ca == Uncategorised) != (cb == Uncategorised) {
				return cb == Uncategorised
			}
			return strings.ToLower(ca) < strings.ToLower(cb)
		}
		if !strings.EqualFold(a.Title, b.Title) {
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		}
		return a.URL < b.URL
	})
	return subs
}

// ImportSubscriptions adds every feed in subs that is not already subscribed
// (matched by URL). It never changes or removes an existing feed, so it is
// safe to run on every launch; it returns how many feeds were added. Items
// and icons are filled in by the next refresh, not here.
func (s *Store) ImportSubscriptions(subs Subscriptions, now time.Time) (added int) {
	for _, fe := range subs.Feeds {
		if strings.TrimSpace(fe.URL) == "" || s.Find(fe.URL) != nil {
			continue
		}
		s.Add(&Feed{URL: fe.URL, SiteURL: fe.SiteURL, Title: fe.Title, Category: fe.Category}, now)
		added++
	}
	return added
}

// ReadSubscriptions reads a feeds file. A missing file returns an empty list
// and no error, so a first launch on a new machine is not a failure.
func ReadSubscriptions(path string) (Subscriptions, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Subscriptions{Version: subscriptionsVersion}, nil
	}
	if err != nil {
		return Subscriptions{}, err
	}
	var subs Subscriptions
	if err := json.Unmarshal(b, &subs); err != nil {
		return Subscriptions{}, err
	}
	return subs, nil
}

// WriteSubscriptions writes subs to path as indented JSON (diff-friendly for
// version control), atomically and owner-only.
func WriteSubscriptions(path string, subs Subscriptions) error {
	if subs.Version == 0 {
		subs.Version = subscriptionsVersion
	}
	b, err := json.MarshalIndent(subs, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(b, '\n'))
}

// Find returns the feed with this URL, or nil.
func (s *Store) Find(url string) *Feed {
	for _, f := range s.Feeds {
		if f.URL == url {
			return f
		}
	}
	return nil
}

// Add appends a feed unless its URL is already subscribed; it returns the stored feed.
func (s *Store) Add(f *Feed, now time.Time) *Feed {
	if old := s.Find(f.URL); old != nil {
		return old
	}
	if f.Added.IsZero() {
		f.Added = now
	}
	s.Feeds = append(s.Feeds, f)
	return f
}

// Remove deletes the feed with the given URL, along with its open-event history
// so ranking and the portable feeds file don't keep stale entries. It reports
// whether a feed was removed.
func (s *Store) Remove(url string) bool {
	i := slices.IndexFunc(s.Feeds, func(f *Feed) bool { return f.URL == url })
	if i < 0 {
		return false
	}
	s.Feeds = slices.Delete(s.Feeds, i, i+1)
	s.Opens = slices.DeleteFunc(s.Opens, func(e OpenEvent) bool { return e.Feed == url })
	return true
}

// RenameCategory moves every feed whose display category is `from` to the
// category `to` (trimmed). It returns how many feeds were changed. Renaming to
// "" moves them to Uncategorised; the caller is expected to guard against that.
func (s *Store) RenameCategory(from, to string) int {
	to = strings.TrimSpace(to)
	n := 0
	for _, f := range s.Feeds {
		if CategoryName(f.Category) == from {
			f.Category = to
			n++
		}
	}
	return n
}

// Merge folds freshly fetched items into a feed. New GUIDs get FirstSeen = now,
// which is what drives the "new since you last looked" ball.
func (f *Feed) Merge(fetched []*Item, now time.Time) (added int) {
	byID := make(map[string]*Item, len(f.Items))
	for _, it := range f.Items {
		byID[it.GUID] = it
	}
	for _, n := range fetched {
		if old, ok := byID[n.GUID]; ok {
			old.Title, old.Link, old.Excerpt, old.Content = n.Title, n.Link, n.Excerpt, n.Content
			if !n.Published.IsZero() {
				old.Published = n.Published
			}
			continue
		}
		n.FirstSeen = now
		n.Feed = f
		f.Items = append(f.Items, n)
		byID[n.GUID] = n
		added++
	}
	sort.SliceStable(f.Items, func(i, j int) bool { return f.Items[i].When().After(f.Items[j].When()) })
	if len(f.Items) > maxItemsPerFeed {
		f.Items = f.Items[:maxItemsPerFeed]
	}
	f.LastFetch = now
	return added
}

// HasNew reports whether the feed has unread items that arrived after both the
// baseline (when the app was last opened or brought to the foreground) and the
// last time the user looked at this feed.
func (f *Feed) HasNew(baseline time.Time) bool {
	since := baseline
	if f.LastViewed.After(since) {
		since = f.LastViewed
	}
	for _, it := range f.Items {
		if !it.Read && it.FirstSeen.After(since) {
			return true
		}
	}
	return false
}

// HasUnread reports whether the feed has any unread item, whenever it was first
// seen. The rail shows the blue ball for this as well as for HasNew, so a feed
// with posts still to read stays marked until they are opened.
func (f *Feed) HasUnread() bool {
	for _, it := range f.Items {
		if !it.Read {
			return true
		}
	}
	return false
}

// RecordOpen notes that the user opened an item; this feeds the ranking.
func (s *Store) RecordOpen(it *Item, now time.Time) {
	it.Read = true
	s.Opens = append(s.Opens, OpenEvent{Feed: it.Feed.URL, At: now})
	if len(s.Opens) > maxOpenEvents {
		s.Opens = s.Opens[len(s.Opens)-maxOpenEvents:]
	}
}

// Score estimates how likely the user is to read this feed next: every past
// open counts 1, halving every HalfLife, plus a fading boost for new feeds.
func (s *Store) Score(f *Feed, now time.Time) float64 {
	score := 0.0
	for _, e := range s.Opens {
		if e.Feed == f.URL {
			score += decay(now.Sub(e.At), HalfLife)
		}
	}
	return score + newFeedBoost*decay(now.Sub(f.Added), newFeedHalfLife)
}

func decay(age, half time.Duration) float64 {
	if age < 0 {
		age = 0
	}
	return math.Pow(0.5, float64(age)/float64(half))
}

// Group is one category's feeds in rail order.
type Group struct {
	Category string
	Feeds    []*Feed
}

// CategoryName returns the display category, mapping "" to Uncategorised.
func CategoryName(c string) string {
	if strings.TrimSpace(c) == "" {
		return Uncategorised
	}
	return strings.TrimSpace(c)
}

// Ordered returns the rail: categories A–Z (Uncategorised last), and within a
// category feeds by Score, highest first, ties by title.
func (s *Store) Ordered(now time.Time) []Group {
	byCat := map[string][]*Feed{}
	for _, f := range s.Feeds {
		c := CategoryName(f.Category)
		byCat[c] = append(byCat[c], f)
	}
	cats := make([]string, 0, len(byCat))
	for c := range byCat {
		cats = append(cats, c)
	}
	sort.Slice(cats, func(i, j int) bool {
		if (cats[i] == Uncategorised) != (cats[j] == Uncategorised) {
			return cats[j] == Uncategorised
		}
		return strings.ToLower(cats[i]) < strings.ToLower(cats[j])
	})
	out := make([]Group, 0, len(cats))
	for _, c := range cats {
		fs := byCat[c]
		scores := make(map[*Feed]float64, len(fs))
		for _, f := range fs {
			scores[f] = s.Score(f, now)
		}
		sort.SliceStable(fs, func(i, j int) bool {
			if scores[fs[i]] != scores[fs[j]] {
				return scores[fs[i]] > scores[fs[j]]
			}
			return strings.ToLower(fs[i].Title) < strings.ToLower(fs[j].Title)
		})
		out = append(out, Group{c, fs})
	}
	return out
}

// Categories lists the categories in use, in rail order.
func (s *Store) Categories() []string {
	var out []string
	for _, g := range s.Ordered(time.Now()) {
		if g.Category != Uncategorised {
			out = append(out, g.Category)
		}
	}
	return out
}

// Items returns the items for one feed, or for every feed (newest first) when f is nil.
func (s *Store) Items(f *Feed) []*Item {
	if f != nil {
		return f.Items
	}
	return s.merged(s.Feeds)
}

// ItemsForCategory returns the items of every feed whose display category is c
// (as given by CategoryName), newest first.
func (s *Store) ItemsForCategory(c string) []*Item {
	var fs []*Feed
	for _, f := range s.Feeds {
		if CategoryName(f.Category) == c {
			fs = append(fs, f)
		}
	}
	return s.merged(fs)
}

// merged collects the items of the given feeds, newest first, capped at 500.
func (s *Store) merged(fs []*Feed) []*Item {
	var all []*Item
	for _, f := range fs {
		all = append(all, f.Items...)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].When().After(all[j].When()) })
	if len(all) > 500 {
		all = all[:500]
	}
	return all
}

// HasCategory reports whether any feed is in the display category c.
func (s *Store) HasCategory(c string) bool {
	for _, f := range s.Feeds {
		if CategoryName(f.Category) == c {
			return true
		}
	}
	return false
}
