// Package cache owns Stillwater's on-disk store of site icons and article
// images. It is the one home for the facts a caller would otherwise have to
// know about that store: where the bytes live (an icons/ and an images/ dir
// under one root), how a file is named (content-addressed from its URL/host),
// that images are scaled and re-encoded to PNG on the way in and read back
// through, that directories are created 0o750, and the faint placeholder shown
// while a reader image downloads. fetch writes icons and images through it and
// reader asks it for the placeholder, so the layout and naming contract — in
// particular that the "_"-prefixed placeholder never collides with a 16-hex
// content key — is stated in exactly one place.
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	idraw "image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sync"

	xdraw "golang.org/x/image/draw"
)

const (
	dirPerm  = 0o750
	filePerm = 0o600

	iconMaxPixel = 256 // rail icons render small; cap icons here

	placeholderName      = "_placeholder.png"
	placeholderW         = 1400
	placeholderH         = 260
	placeholderGreyAlpha = 0x30
)

// Cache reads and writes cached icons and images under one root directory.
// The zero value is not usable; use New.
type Cache struct {
	root string

	phOnce sync.Once
	phPath string
	phErr  error
}

// New returns a Cache rooted at dir (e.g. os.UserCacheDir()/stillwater).
func New(dir string) *Cache { return &Cache{root: dir} }

func (c *Cache) iconsDir() string  { return filepath.Join(c.root, "icons") }
func (c *Cache) imagesDir() string { return filepath.Join(c.root, "images") }

// ImagePath returns the cached PNG path for src and whether that file already
// exists. When it does, the caller can skip the download; when it does not, the
// caller downloads and hands the decoded image to PutImage.
func (c *Cache) ImagePath(src string) (path string, ok bool) {
	p := filepath.Join(c.imagesDir(), hashOf(src)+".png")
	if _, err := os.Stat(p); err == nil {
		return p, true
	}
	return p, false
}

// PutImage scales img to at most maxW pixels wide and stores it as the PNG for
// src, returning the cached path.
func (c *Cache) PutImage(src string, img image.Image, maxW int) (string, error) {
	return c.putPNG(c.imagesDir(), hashOf(src), shrink(img, maxW))
}

// PutIconPNG scales img to a rail-sized icon and stores it as the host's PNG
// icon, returning the cached path.
func (c *Cache) PutIconPNG(host string, img image.Image) (string, error) {
	return c.putPNG(c.iconsDir(), hashOf(host), shrink(img, iconMaxPixel))
}

// PutIconSVG stores raw SVG bytes as the host's icon, returning the cached path.
func (c *Cache) PutIconSVG(host string, svg []byte) (string, error) {
	dir := c.iconsDir()
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return "", err
	}
	p := filepath.Join(dir, hashOf(host)+".svg")
	return p, os.WriteFile(p, svg, filePerm)
}

// Placeholder returns the path of the faint grey image shown in an image's
// place while it downloads. It is generated once (per process and on disk) and
// reused.
func (c *Cache) Placeholder() (string, error) {
	c.phOnce.Do(func() {
		dir := c.imagesDir()
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			c.phErr = err
			return
		}
		p := filepath.Join(dir, placeholderName)
		if _, err := os.Stat(p); err != nil {
			im := image.NewRGBA(image.Rect(0, 0, placeholderW, placeholderH))
			grey := color.RGBA{R: 0x9e, G: 0x9e, B: 0x9e, A: placeholderGreyAlpha}
			idraw.Draw(im, im.Bounds(), &image.Uniform{C: grey}, image.Point{}, idraw.Src)
			if err := writePNG(p, im); err != nil {
				c.phErr = err
				return
			}
		}
		c.phPath = p
	})
	return c.phPath, c.phErr
}

func (c *Cache) putPNG(dir, key string, img image.Image) (string, error) {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return "", err
	}
	p := filepath.Join(dir, key+".png")
	return p, writePNG(p, img)
}

// shrink scales img down to at most maxW pixels wide, preserving aspect ratio;
// an image already within the limit is returned unchanged.
func shrink(img image.Image, maxW int) image.Image {
	b := img.Bounds()
	if b.Dx() <= maxW {
		return img
	}
	h := max(b.Dy()*maxW/b.Dx(), 1)
	dst := image.NewRGBA(image.Rect(0, 0, maxW, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}

func writePNG(p string, img image.Image) error {
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// hashOf returns a short, stable, filesystem-safe key for a URL or host. It is
// used only to name cached files, not for security, so a truncated digest is
// fine. The 16-hex result never starts with "_", so it cannot collide with the
// placeholder's reserved name.
func hashOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}
