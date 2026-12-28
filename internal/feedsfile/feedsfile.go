// Package feedsfile is the portable Feeds file (feeds.json): the small,
// version-control-friendly list of subscriptions kept in the user's config
// directory for a dotfiles repo. It owns where the file lives, loading it
// additively into the store at launch, and rewriting it when the subscription
// set changes — the one place that knows the Feeds file, over the store's
// subscription primitives. It returns errors rather than logging, so callers
// decide how loudly to complain.
package feedsfile

import (
	"os"
	"path/filepath"
	"time"

	"github.com/heyjdp/stillwater/internal/store"
)

// File is the portable feeds file at a path. An empty path disables it: LoadInto
// and Save become no-ops, which is the default so tests do no file I/O.
type File struct {
	path string
}

// New returns the Feeds file at path ("" disables it).
func New(path string) *File { return &File{path: path} }

// DefaultPath returns where the portable feeds file lives
// (<user config dir>/stillwater/feeds.json), or an error if the OS has no user
// config directory (in which case callers pass "" to New to disable the file).
func DefaultPath() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfg, "stillwater", "feeds.json"), nil
}

// Path returns the file's path ("" when disabled), for log messages.
func (f *File) Path() string { return f.path }

// LoadInto imports the file's subscriptions into s additively (never removing a
// feed), returning how many were added. A disabled file adds nothing; a missing
// file is not an error.
func (f *File) LoadInto(s *store.Store, now time.Time) (added int, err error) {
	if f.path == "" {
		return 0, nil
	}
	subs, err := store.ReadSubscriptions(f.path)
	if err != nil {
		return 0, err
	}
	return s.ImportSubscriptions(subs, now), nil
}

// Save rewrites the file with s's current subscriptions. A disabled file is a
// no-op.
func (f *File) Save(s *store.Store) error {
	if f.path == "" {
		return nil
	}
	return store.WriteSubscriptions(f.path, s.Subscriptions())
}
