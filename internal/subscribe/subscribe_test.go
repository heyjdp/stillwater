package subscribe

import (
	"context"
	"errors"
	"testing"

	"github.com/heyjdp/stillwater/internal/store"
)

// fakeFetcher is the second adapter behind subscribe.Fetcher — the in-memory one
// that makes the seam real and lets discovery be tested with no network.
type fakeFetcher struct {
	feed    *store.Feed
	items   []*store.Item
	err     error
	icon    string
	iconErr error
	iconFor string // records the site URL Icon was asked for
}

func (f *fakeFetcher) Discover(context.Context, string) (*store.Feed, []*store.Item, error) {
	return f.feed, f.items, f.err
}

func (f *fakeFetcher) Icon(_ context.Context, siteURL string) (string, error) {
	f.iconFor = siteURL
	return f.icon, f.iconErr
}

func TestDoSetsCategoryAndIcon(t *testing.T) {
	f := &fakeFetcher{
		feed:  &store.Feed{SiteURL: "https://ex.com", Title: "Ex"},
		items: []*store.Item{{GUID: "1"}},
		icon:  "icon.png",
	}
	res, err := Do(context.Background(), f, "https://ex.com", "  Tech  ")
	if err != nil {
		t.Fatal(err)
	}
	if res.Feed.Category != "Tech" {
		t.Errorf("category = %q, want trimmed \"Tech\"", res.Feed.Category)
	}
	if res.Feed.IconFile != "icon.png" {
		t.Errorf("icon = %q, want icon.png", res.Feed.IconFile)
	}
	if f.iconFor != "https://ex.com" {
		t.Errorf("icon fetched for %q, want the feed's site URL", f.iconFor)
	}
	if len(res.Items) != 1 {
		t.Errorf("items = %d, want 1", len(res.Items))
	}
}

func TestDoReturnsDiscoverError(t *testing.T) {
	boom := errors.New("boom")
	if _, err := Do(context.Background(), &fakeFetcher{err: boom}, "bad", ""); !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
}

// An icon failure must not fail the subscription: the feed still comes back,
// iconless.
func TestDoToleratesIconFailure(t *testing.T) {
	f := &fakeFetcher{
		feed:    &store.Feed{SiteURL: "https://ex.com", Title: "Ex"},
		iconErr: errors.New("no icon"),
	}
	res, err := Do(context.Background(), f, "https://ex.com", "News")
	if err != nil {
		t.Fatalf("an icon failure should not fail the subscription, got %v", err)
	}
	if res.Feed.IconFile != "" {
		t.Errorf("iconless feed should have no IconFile, got %q", res.Feed.IconFile)
	}
	if res.Feed.Category != "News" {
		t.Errorf("category = %q, want News", res.Feed.Category)
	}
}
