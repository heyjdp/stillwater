// Package subscribe turns a raw URL into a ready-to-add subscription: it
// discovers the feed and its first items, fetches the site icon, and sets the
// chosen category. It performs no store or UI side-effects — the caller adds the
// Result to the store on its own thread — so discovery, the icon fetch and the
// error path are testable without a window.
package subscribe

import (
	"context"
	"strings"
	"time"

	"github.com/heyjdp/stillwater/internal/store"
)

// timeout bounds a single discover-and-icon attempt.
const timeout = 45 * time.Second

// Fetcher is what a subscription needs from the network: feed discovery and the
// site icon. *fetch.Client satisfies it; tests supply a fake.
type Fetcher interface {
	Discover(ctx context.Context, rawURL string) (*store.Feed, []*store.Item, error)
	Icon(ctx context.Context, siteURL string) (path string, err error)
}

// Result is a discovered subscription: the feed (with category set and icon
// filled in) and its first items, ready for the caller to add to the store.
type Result struct {
	Feed  *store.Feed
	Items []*store.Item
}

// Do discovers the feed at rawURL (bounded by its own timeout), fetches its
// icon, sets the category, and returns the result. A discovery failure is
// returned as an error; an icon failure is not — the feed still subscribes,
// iconless.
func Do(ctx context.Context, f Fetcher, rawURL, category string) (*Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	feed, items, err := f.Discover(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	feed.IconFile, _ = f.Icon(ctx, feed.SiteURL)
	feed.Category = strings.TrimSpace(category)
	return &Result{Feed: feed, Items: items}, nil
}
