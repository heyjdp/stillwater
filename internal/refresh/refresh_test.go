package refresh

import (
	"context"
	"errors"
	"testing"

	"github.com/heyjdp/stillwater/internal/store"
)

// fakeFetcher is the second adapter behind refresh.Fetcher — the in-memory one
// that makes the seam real and lets the refresh pass be tested with no network.
// Each feed URL is scripted with the reply FetchCond should give; Icon returns a
// fixed filename so WantIcon can be checked.
type fakeFetcher struct {
	reply map[string]fakeReply
	icon  string
}

type fakeReply struct {
	items       []*store.Item
	etag, mod   string
	notModified bool
	err         error
}

func (f fakeFetcher) FetchCond(_ context.Context, url, _, _ string) ([]*store.Item, string, string, bool, error) {
	r := f.reply[url]
	return r.items, r.etag, r.mod, r.notModified, r.err
}

func (f fakeFetcher) Icon(_ context.Context, _ string) (string, error) {
	return f.icon, nil
}

func TestRunClassifiesEachOutcome(t *testing.T) {
	updated := &store.Feed{URL: "u"}
	unchanged := &store.Feed{URL: "n"}
	failed := &store.Feed{URL: "e"}
	boom := errors.New("boom")

	f := fakeFetcher{
		icon: "icon.png",
		reply: map[string]fakeReply{
			"u": {items: []*store.Item{{GUID: "1"}}, etag: "E", mod: "M"},
			"n": {notModified: true},
			"e": {err: boom},
		},
	}
	targets := []Target{
		{Feed: updated, URL: "u", WantIcon: true},
		{Feed: unchanged, URL: "n"},
		{Feed: failed, URL: "e", WantIcon: true},
	}

	got := Run(context.Background(), f, targets)
	if len(got) != 3 {
		t.Fatalf("want 3 results, got %d", len(got))
	}

	// Results come back in target order.
	if got[0].Feed != updated || got[1].Feed != unchanged || got[2].Feed != failed {
		t.Fatalf("results out of target order: %v", got)
	}

	if got[0].Outcome != Updated {
		t.Errorf("feed u: outcome = %v, want Updated", got[0].Outcome)
	}
	if len(got[0].Items) != 1 || got[0].ETag != "E" || got[0].LastMod != "M" {
		t.Errorf("feed u: updated fields wrong: %+v", got[0])
	}
	if got[0].Icon != "icon.png" {
		t.Errorf("feed u: WantIcon should fetch the icon, got %q", got[0].Icon)
	}

	if got[1].Outcome != Unchanged {
		t.Errorf("feed n: outcome = %v, want Unchanged", got[1].Outcome)
	}
	if got[1].Icon != "" {
		t.Errorf("feed n: no icon wanted, got %q", got[1].Icon)
	}

	if got[2].Outcome != Failed || !errors.Is(got[2].Err, boom) {
		t.Errorf("feed e: outcome = %v, err = %v; want Failed/boom", got[2].Outcome, got[2].Err)
	}
}

func TestRunEmpty(t *testing.T) {
	if got := Run(context.Background(), fakeFetcher{}, nil); len(got) != 0 {
		t.Errorf("empty targets should give no results, got %d", len(got))
	}
}
