package cache

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func solid(w, h int) image.Image { return image.NewRGBA(image.Rect(0, 0, w, h)) }

func decodeDims(t *testing.T, path string) (w, h int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	b := im.Bounds()
	return b.Dx(), b.Dy()
}

func TestPutImageIsContentAddressedAndReadThrough(t *testing.T) {
	c := New(t.TempDir())

	// Before writing, the path is well-formed but not present.
	p0, ok := c.ImagePath("https://example.com/a.jpg")
	if ok {
		t.Fatal("ImagePath reported a file that was never written")
	}
	if filepath.Ext(p0) != ".png" {
		t.Fatalf("image path should be a .png, got %s", p0)
	}

	p1, err := c.PutImage("https://example.com/a.jpg", solid(10, 10), 1400)
	if err != nil {
		t.Fatalf("PutImage: %v", err)
	}
	if p1 != p0 {
		t.Fatalf("Put path %s should match the read-through path %s", p1, p0)
	}

	// Now the read-through sees it.
	if _, ok := c.ImagePath("https://example.com/a.jpg"); !ok {
		t.Fatal("ImagePath did not see the written file")
	}

	// Same source → same path; different source → different path.
	again, _ := c.ImagePath("https://example.com/a.jpg")
	if again != p1 {
		t.Fatalf("same src gave different paths: %s vs %s", again, p1)
	}
	other, _ := c.ImagePath("https://example.com/b.jpg")
	if other == p1 {
		t.Fatal("different sources collided on one path")
	}
}

func TestPutImageScalesDownButNotUp(t *testing.T) {
	c := New(t.TempDir())

	wide, err := c.PutImage("wide", solid(2000, 1000), 1400)
	if err != nil {
		t.Fatalf("PutImage wide: %v", err)
	}
	if w, h := decodeDims(t, wide); w != 1400 || h != 700 {
		t.Fatalf("expected 1400x700 after scaling, got %dx%d", w, h)
	}

	small, err := c.PutImage("small", solid(800, 400), 1400)
	if err != nil {
		t.Fatalf("PutImage small: %v", err)
	}
	if w, h := decodeDims(t, small); w != 800 || h != 400 {
		t.Fatalf("an image within the limit should be unchanged, got %dx%d", w, h)
	}
}

func TestIconsArePNGorSVGUnderIconsDir(t *testing.T) {
	c := New(t.TempDir())

	pngPath, err := c.PutIconPNG("example.com", solid(512, 512))
	if err != nil {
		t.Fatalf("PutIconPNG: %v", err)
	}
	if filepath.Ext(pngPath) != ".png" || filepath.Base(filepath.Dir(pngPath)) != "icons" {
		t.Fatalf("icon PNG in wrong place: %s", pngPath)
	}
	if w, _ := decodeDims(t, pngPath); w != iconMaxPixel {
		t.Fatalf("icon PNG should be scaled to %d px, got %d", iconMaxPixel, w)
	}

	svgPath, err := c.PutIconSVG("example.org", []byte("<svg/>"))
	if err != nil {
		t.Fatalf("PutIconSVG: %v", err)
	}
	if filepath.Ext(svgPath) != ".svg" {
		t.Fatalf("icon SVG should be a .svg, got %s", svgPath)
	}
	if b, _ := os.ReadFile(svgPath); string(b) != "<svg/>" {
		t.Fatalf("SVG bytes not stored verbatim: %q", b)
	}
}

func TestPlaceholderIsStableAndCannotCollide(t *testing.T) {
	c := New(t.TempDir())

	p1, err := c.Placeholder()
	if err != nil {
		t.Fatalf("Placeholder: %v", err)
	}
	if _, err := os.Stat(p1); err != nil {
		t.Fatalf("placeholder file missing: %v", err)
	}
	p2, _ := c.Placeholder()
	if p2 != p1 {
		t.Fatalf("placeholder path not stable: %s vs %s", p1, p2)
	}

	// The placeholder shares the images/ dir with content-addressed files, so
	// its reserved "_"-prefixed name must never be a possible hash key.
	if !strings.HasPrefix(filepath.Base(p1), "_") {
		t.Fatalf("placeholder name should be _-prefixed, got %s", filepath.Base(p1))
	}
	if strings.HasPrefix(hashOf("anything"), "_") {
		t.Fatal("hashOf produced a _-prefixed key — could collide with the placeholder")
	}
}
