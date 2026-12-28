// Package main is the entry point for Stillwater, a calm feed reader.
//
// Run it with: go run ./cmd/stillwater
package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2/app"

	"github.com/heyjdp/stillwater/internal/feedsfile"
	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
	"github.com/heyjdp/stillwater/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=..." (see the
// Makefile); a plain go build or go run leaves it as "dev".
var version = "dev"

// appID identifies the app to Fyne (its storage and preferences folder) and
// to macOS (the bundle ID, set from the Makefile's APP_ID, which must match).
// It decides where user data is stored, so it must not change once people
// have used the app.
const appID = "io.github.heyjdp.stillwater"

func main() {
	if err := run(); err != nil {
		slog.Error("stillwater failed", "err", err)
		os.Exit(1)
	}
}

// run sets up and runs the application. It returns an error instead of
// calling os.Exit, so deferred cleanup runs and main stays testable.
func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	slog.Info("starting stillwater", "version", version)

	a := app.NewWithID(appID)
	a.Settings().SetTheme(ui.Theme{})

	// Stored state lives under Fyne's per-app storage root (on macOS,
	// ~/Library/Application Support/fyne/<app id>/).
	dir := a.Storage().RootURI().Path()
	s, err := store.Load(dir)
	if err != nil {
		return fmt.Errorf("load the store from %q: %w", dir, err)
	}

	// Downloaded icons and images are cache, not state, so they go under the
	// OS cache directory; fall back to the storage root if there is none.
	cache, err := os.UserCacheDir()
	if err != nil {
		slog.Warn("no user cache directory; caching under app storage", "err", err)
		cache = dir
	}

	// The portable feeds file (feeds.json) lives in the user config directory
	// (e.g. ~/.config/stillwater on Linux), so it can be committed to a
	// dotfiles repo and used to recreate subscriptions on another machine.
	// It is imported additively here (never deletes a feed) and rewritten by
	// the UI whenever the subscription set changes.
	feedsPath, err := feedsfile.DefaultPath()
	if err != nil {
		slog.Warn("no user config directory; feeds file disabled", "err", err)
	}
	feeds := feedsfile.New(feedsPath) // "" (disabled) when there was no config dir
	if n, err := feeds.LoadInto(s, time.Now()); err != nil {
		slog.Warn("could not read the feeds file", "path", feeds.Path(), "err", err)
	} else if n > 0 {
		slog.Info("imported feeds from the feeds file", "added", n, "path", feeds.Path())
		if err := s.Save(); err != nil {
			return fmt.Errorf("save after importing feeds: %w", err)
		}
	}

	w := a.NewWindow("Stillwater")
	u := ui.New(w, s, fetch.New(filepath.Join(cache, "stillwater")))
	u.Feeds = feeds
	u.Version = version
	w.SetContent(u.Content())
	u.RestoreWindowSize(1280, 820) // last-used size, or this default on first launch
	u.Start(a)
	w.ShowAndRun()
	return nil
}
