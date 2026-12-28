// Package refresh runs the feed-refresh pass: given a set of targets it fetches
// each one concurrently (conditional GET plus, when asked, the site icon) and
// returns a Result per target describing what happened — failed, unchanged, or
// updated. It performs no side-effects on the feeds or the store; the caller
// applies each Result on its own thread, which keeps the single-threaded store
// single-threaded and makes the error/unchanged/updated decision a value that
// can be asserted on without a running UI.
package refresh

import (
	"context"
	"sync"
	"time"

	"github.com/heyjdp/stillwater/internal/store"
)

const (
	maxConcurrent = 4                // feeds fetched at once
	perFeed       = 30 * time.Second // timeout for one feed's fetch
)

// Fetcher is what a refresh needs from the network: a conditional feed GET and
// an icon lookup. *fetch.Client satisfies it; tests supply a fake.
type Fetcher interface {
	FetchCond(ctx context.Context, feedURL, etag, lastMod string) (items []*store.Item, newETag, newLastMod string, notModified bool, err error)
	Icon(ctx context.Context, siteURL string) (string, error)
}

// Target is one feed to refresh: the feed to apply the result to (opaque to
// refresh — it is only handed back in Result), plus the snapshot of fields the
// fetch reads. The caller snapshots these on its own thread so refresh never
// touches the store.
type Target struct {
	Feed     *store.Feed
	URL      string
	SiteURL  string
	ETag     string
	LastMod  string
	WantIcon bool
}

// Outcome is which of the three things a conditional GET did.
type Outcome int

// The outcomes a single feed's conditional GET can have.
const (
	Failed    Outcome = iota // the fetch errored
	Unchanged                // 304 Not Modified — nothing new, but it's fresh
	Updated                  // new items were fetched
)

// Result is the outcome of refreshing one Target. Only the fields named for the
// outcome are meaningful: Err on Failed; Items/ETag/LastMod on Updated. Icon is
// set (to the cached filename) only when a new icon was fetched, for any outcome.
type Result struct {
	Feed    *store.Feed
	Outcome Outcome
	Items   []*store.Item
	ETag    string
	LastMod string
	Err     error
	Icon    string
}

// Run fetches every target concurrently (at most maxConcurrent at once) and
// returns a Result per target. Results come back in target order. ctx cancels
// the whole pass; each feed additionally gets its own perFeed timeout.
func Run(ctx context.Context, f Fetcher, targets []Target) []Result {
	results := make([]Result, len(targets))
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = fetchOne(ctx, f, &t)
		}()
	}
	wg.Wait()
	return results
}

// fetchOne refreshes a single target: a conditional GET and, if asked, the icon.
func fetchOne(ctx context.Context, f Fetcher, t *Target) Result {
	fctx, cancel := context.WithTimeout(ctx, perFeed)
	defer cancel()
	items, etag, lastMod, notModified, err := f.FetchCond(fctx, t.URL, t.ETag, t.LastMod)
	r := Result{Feed: t.Feed}
	if t.WantIcon {
		r.Icon, _ = f.Icon(fctx, t.SiteURL)
	}
	switch {
	case err != nil:
		r.Outcome, r.Err = Failed, err
	case notModified:
		r.Outcome = Unchanged
	default:
		r.Outcome, r.Items, r.ETag, r.LastMod = Updated, items, etag, lastMod
	}
	return r
}
