// Package reader turns a post into the reader view: it fetches the post's web
// page, converts its HTML to RichText (via htmlrt), falls back to the feed's own
// copy when the page can't be used, and lays the result out as a column of
// blocks whose images stream in one at a time. The whole flow sits behind Load
// and Stream so callers (and tests) cross one seam instead of the UI.
package reader

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/cache"
	"github.com/heyjdp/stillwater/internal/htmlrt"
	"github.com/heyjdp/stillwater/internal/store"
)

const (
	maxImages         = 60   // enough to show most photo galleries; the rest get a note
	imageMaxPixel     = 1400 // RichText shows images at half their pixel width
	fullArticleWords  = 150  // a feed copy this long is treated as the full article, not a teaser
	maxReaderSegments = 4000 // RichText lays the whole page out on the UI thread, so cap it
	pageTimeout       = 60 * time.Second
)

// Fetcher is what the reader needs from the network: the article page and its
// images. *fetch.Client satisfies it; tests supply a fake.
type Fetcher interface {
	Page(ctx context.Context, link string) (doc string, final *url.URL, err error)
	Image(ctx context.Context, src string, maxW int) (path string, err error)
}

// Reader loads posts into reader views. It is safe to reuse across posts.
type Reader struct {
	fetch  Fetcher
	cache  *cache.Cache // owns the image-loading placeholder
	phOnce sync.Once
	phURI  fyne.URI
}

// New returns a Reader that fetches through f and takes its image-loading
// placeholder from c (the same cache the fetcher writes images to).
func New(f Fetcher, c *cache.Cache) *Reader {
	return &Reader{fetch: f, cache: c}
}

// Article is a laid-out post: Blocks is the column to show immediately; its
// images are still to load (see Stream).
type Article struct {
	Blocks []fyne.CanvasObject
	imgs   []blockImage
}

// blockImage ties an image segment to the block that renders it, so Stream can
// refresh just that block when the picture arrives.
type blockImage struct {
	seg   *widget.ImageSegment
	src   *url.URL
	block *widget.RichText
}

// Load fetches the post's page, converts it (or falls back to the feed copy),
// and lays it out into blocks. It does not download images — call Stream for
// that. The page fetch is bounded; images then load for as long as the caller
// keeps streaming.
func (r *Reader) Load(ctx context.Context, it *store.Item) *Article {
	pctx, cancel := context.WithTimeout(ctx, pageTimeout)
	segs, refs := r.segments(pctx, it)
	cancel()
	blocks, byRef := splitBlocks(segs, refs)
	a := &Article{Blocks: blocks}
	for _, ref := range refs {
		if b := byRef[ref.Seg]; b != nil {
			a.imgs = append(a.imgs, blockImage{seg: ref.Seg, src: ref.Src, block: b})
		}
	}
	return a
}

// Stream downloads the article's images one at a time (on the caller's
// goroutine) and, for each, calls apply with a closure that swaps the image into
// its block and refreshes only that block — never the whole article, so a long,
// picture-heavy page stays scrollable while it fills in top to bottom. apply runs
// the closure where widget mutation is allowed: fyne.Do in the app, a direct
// call in tests. Stream returns when ctx is cancelled or all images are done.
func (r *Reader) Stream(ctx context.Context, a *Article, apply func(func())) {
	for _, ref := range a.imgs {
		if ctx.Err() != nil {
			return
		}
		path, err := r.fetch.Image(ctx, ref.src.String(), imageMaxPixel)
		if err != nil {
			continue // leave the faint placeholder in place
		}
		uri := storage.NewFileURI(path)
		seg, block := ref.seg, ref.block
		apply(func() {
			seg.Source = uri
			block.Refresh()
		})
	}
}

// segments fetches and converts the post's page, falling back to the feed's own
// copy of the post when the page can't be fetched or used.
func (r *Reader) segments(ctx context.Context, it *store.Item) ([]widget.RichTextSegment, []*htmlrt.ImageRef) {
	n := 0
	// Give each eligible image a placeholder now; Stream downloads the real
	// pictures afterwards (see htmlrt.Page.Images) so the text shows without waiting.
	img := func(src *url.URL, _ string) fyne.URI {
		if n >= maxImages || (src.Scheme != "http" && src.Scheme != "https") {
			return nil
		}
		ph := r.placeholder()
		if ph == nil {
			return nil
		}
		n++
		return ph
	}
	heading := &widget.TextSegment{Style: widget.RichTextStyleHeading, Text: it.Title}
	// A heading is inline, so it needs a trailing block break or the next
	// paragraph runs onto its line (see htmlrt: every heading gets this break).
	headBreak := &widget.TextSegment{Style: widget.RichTextStyleParagraph}
	var err error
	if it.Link == "" {
		err = errors.New("the post has no link")
	} else {
		var doc string
		var final *url.URL
		if doc, final, err = r.fetch.Page(ctx, it.Link); err == nil {
			var p *htmlrt.Page
			if p, err = htmlrt.Convert(doc, final, img); err == nil && len(p.Segments) > 0 {
				segs, imgs := capSegments(p.Segments, p.Images)
				if !p.HasH1 {
					segs = append([]widget.RichTextSegment{heading, headBreak}, segs...)
				}
				if p.GalleryTruncated {
					segs = append(segs, readerNote(`Some of this gallery's photos aren't shown here — use “Open in browser” above to see them all.`))
				}
				return segs, imgs
			}
			if err == nil {
				err = errors.New("the page has no readable content")
			}
		}
	}
	// The page couldn't be used. Many publishers (e.g. The Atlantic, which sits
	// behind Cloudflare bot-blocking) syndicate the whole post in their feed, so
	// when the feed copy is a full article we simply show it — no scary note.
	// When it's only a teaser (or empty), a calm line points at the browser,
	// where the "Open in browser" button always works.
	_ = err // the specific fetch error isn't shown to the reader; it's logged by the client
	base, _ := url.Parse(it.Link)
	frag, imgs := htmlrt.Fragment(it.Content, base, img)
	switch {
	case htmlrt.WordCount(it.Content) >= fullArticleWords:
		return append([]widget.RichTextSegment{heading, headBreak}, frag...), imgs
	case len(frag) > 0:
		note := readerNote(`Showing the feed's summary of this post — use “Open in browser” above for the full page.`)
		return append([]widget.RichTextSegment{heading, headBreak, note}, frag...), imgs
	default:
		note := readerNote(`This post's page couldn't be loaded here — use “Open in browser” above to read it.`)
		return []widget.RichTextSegment{heading, headBreak, note}, nil
	}
}

// placeholder returns a faint grey image shown in an image's place while it
// downloads. It is generated once and cached on disk.
func (r *Reader) placeholder() fyne.URI {
	r.phOnce.Do(func() {
		if path, err := r.cache.Placeholder(); err == nil {
			r.phURI = storage.NewFileURI(path)
		}
	})
	return r.phURI
}

// readerNote is a quiet, italic placeholder-coloured line used for reader asides.
func readerNote(text string) *widget.TextSegment {
	return &widget.TextSegment{
		Style: widget.RichTextStyle{ColorName: theme.ColorNamePlaceHolder, TextStyle: fyne.TextStyle{Italic: true}},
		Text:  text,
	}
}

// capSegments truncates a pathologically long page (RichText lays the whole page
// out on the UI thread) and drops image refs that fall past the cut.
func capSegments(segs []widget.RichTextSegment, imgs []*htmlrt.ImageRef) ([]widget.RichTextSegment, []*htmlrt.ImageRef) {
	if len(segs) <= maxReaderSegments {
		return segs, imgs
	}
	segs = append(segs[:maxReaderSegments:maxReaderSegments],
		readerNote(`… this article is very long, so it's truncated here — use “Open in browser” above for the rest.`))
	kept := make(map[widget.RichTextSegment]bool, len(segs))
	for _, s := range segs {
		kept[s] = true
	}
	out := imgs[:0:0]
	for _, r := range imgs {
		if kept[r.Seg] {
			out = append(out, r)
		}
	}
	return segs, out
}

// splitBlocks turns the converted article into a column of RichText blocks so
// that a loaded image re-lays-out only its own block, not the whole article
// (which would re-wrap every paragraph and re-decode every image — what froze a
// long, picture-heavy page). Any top-level segment that *contains* an image — a
// bare image, or a list whose items hold images, like a gallery — becomes its
// own block; runs of image-free segments (prose, text-only lists) are gathered
// into blocks that never need refreshing. Images can be nested (e.g. inside list
// items), so each ImageRef is mapped to its block by a recursive walk. Returns
// the blocks in order and, per image, its block.
func splitBlocks(segs []widget.RichTextSegment, imgs []*htmlrt.ImageRef) ([]fyne.CanvasObject, map[*widget.ImageSegment]*widget.RichText) {
	imgSet := make(map[*widget.ImageSegment]bool, len(imgs))
	for _, r := range imgs {
		imgSet[r.Seg] = true
	}
	byRef := make(map[*widget.ImageSegment]*widget.RichText, len(imgs))
	var blocks []fyne.CanvasObject
	var run []widget.RichTextSegment
	newBlock := func(ss ...widget.RichTextSegment) *widget.RichText {
		rt := widget.NewRichText(ss...)
		rt.Wrapping = fyne.TextWrapWord
		blocks = append(blocks, rt)
		return rt
	}
	flush := func() {
		if len(run) > 0 {
			newBlock(run...)
			run = nil
		}
	}
	for _, s := range segs {
		if segmentHasImage(s, imgSet) {
			flush()
			registerImages(s, imgSet, newBlock(s), byRef)
			continue
		}
		run = append(run, s)
	}
	flush()
	if len(blocks) == 0 { // keep an empty page from collapsing the layout
		blocks = append(blocks, widget.NewRichText())
	}
	return blocks, byRef
}

// segmentHasImage reports whether s is, or contains (e.g. in list items), one of
// the tracked image segments.
func segmentHasImage(s widget.RichTextSegment, set map[*widget.ImageSegment]bool) bool {
	switch seg := s.(type) {
	case *widget.ImageSegment:
		return set[seg]
	case *widget.ListSegment:
		for _, it := range seg.Items {
			if segmentHasImage(it, set) {
				return true
			}
		}
	}
	return false
}

// registerImages records, for every tracked image segment within s (nested or
// not), the block RichText that renders it.
func registerImages(s widget.RichTextSegment, set map[*widget.ImageSegment]bool, rt *widget.RichText, m map[*widget.ImageSegment]*widget.RichText) {
	switch seg := s.(type) {
	case *widget.ImageSegment:
		if set[seg] {
			m[seg] = rt
		}
	case *widget.ListSegment:
		for _, it := range seg.Items {
			registerImages(it, set, rt, m)
		}
	}
}
