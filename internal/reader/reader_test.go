package reader

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/heyjdp/stillwater/internal/cache"
	"github.com/heyjdp/stillwater/internal/htmlrt"
	"github.com/heyjdp/stillwater/internal/store"
)

// failFetcher is a Fetcher whose page and image fetches always fail — the
// second adapter that makes the reader's seam real and lets these tests run
// with no network. The note tests use items with no link, so Page is never even
// reached; it fails anyway to prove the fallback doesn't depend on it.
type failFetcher struct{}

func (failFetcher) Page(context.Context, string) (string, *url.URL, error) {
	return "", nil, errors.New("no page")
}

func (failFetcher) Image(context.Context, string, int) (string, error) {
	return "", errors.New("no image")
}

func newReader(t *testing.T) *Reader {
	t.Helper()
	test.NewTempApp(t)
	return New(failFetcher{}, cache.New(t.TempDir()))
}

// blockText joins the text of every TextSegment across an article's blocks.
func blockText(a *Article) string {
	var b strings.Builder
	for _, obj := range a.Blocks {
		rt, ok := obj.(*widget.RichText)
		if !ok {
			continue
		}
		for _, s := range rt.Segments {
			if t, ok := s.(*widget.TextSegment); ok {
				b.WriteString(t.Text)
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

// A feed that carries the whole article (and whose page can't be fetched —
// here, no link at all) is shown plainly, with no fallback note. This is the
// Atlantic case: the 403 page is irrelevant because the feed has the full text.
func TestReaderFullTextFeedHasNoNote(t *testing.T) {
	r := newReader(t)
	f := &store.Feed{Title: "Mag"}
	body := "<p>" + strings.Repeat("word ", 400) + "</p>"
	it := &store.Item{Title: "A long read", Content: body, Feed: f} // no Link → page fetch skipped

	text := blockText(r.Load(context.Background(), it))
	if strings.Contains(strings.ToLower(text), "couldn't") || strings.Contains(text, "summary") {
		t.Errorf("full-text feed should have no fallback note, got:\n%s", text)
	}
	if !strings.Contains(text, "word") {
		t.Errorf("article body should be present, got:\n%s", text)
	}
}

// A thin teaser (and no page) gets a calm note pointing at the browser.
func TestReaderThinFeedShowsNote(t *testing.T) {
	r := newReader(t)
	f := &store.Feed{Title: "Blog"}
	it := &store.Item{Title: "Teaser", Content: "<p>Just a sentence or two.</p>", Feed: f}

	text := strings.ToLower(blockText(r.Load(context.Background(), it)))
	if !strings.Contains(text, "open in browser") {
		t.Errorf("thin feed should point at Open in browser, got:\n%s", text)
	}
}

func TestReaderEmptyContentShowsNote(t *testing.T) {
	r := newReader(t)
	f := &store.Feed{Title: "Blog"}
	it := &store.Item{Title: "Nothing", Content: "", Feed: f}

	text := strings.ToLower(blockText(r.Load(context.Background(), it)))
	if !strings.Contains(text, "couldn't be loaded") {
		t.Errorf("empty feed content should explain the page couldn't load, got:\n%s", text)
	}
}

// capSegments truncates a pathological page and drops image refs past the cut.
func TestCapSegmentsTruncates(t *testing.T) {
	segs := make([]widget.RichTextSegment, maxReaderSegments+50)
	for i := range segs {
		segs[i] = &widget.TextSegment{Text: "x"}
	}
	got, _ := capSegments(segs, nil)
	if len(got) != maxReaderSegments+1 { // the kept prefix plus the truncation note
		t.Fatalf("truncated length = %d, want %d", len(got), maxReaderSegments+1)
	}
	last, ok := got[len(got)-1].(*widget.TextSegment)
	if !ok || !strings.Contains(last.Text, "truncated") {
		t.Errorf("last segment should be the truncation note, got %#v", got[len(got)-1])
	}
}

// splitBlocks must map every image to a block — including images nested inside a
// list (as a Vogue-style gallery lays out each slide), not just the top-level
// ones. Regression for a per-block reader that only showed the first image
// because the rest were nested in ListSegments.
func TestSplitBlocksMapsNestedImages(t *testing.T) {
	top := &widget.ImageSegment{}
	gal1 := &widget.ImageSegment{}
	gal2 := &widget.ImageSegment{}
	list := &widget.ListSegment{Items: []widget.RichTextSegment{
		&widget.TextSegment{Text: "slide one"}, gal1,
		&widget.TextSegment{Text: "slide two"}, gal2,
	}}
	segs := []widget.RichTextSegment{
		top,
		&widget.TextSegment{Text: "intro prose"},
		&widget.TextSegment{Text: "more prose"},
		list,
		&widget.TextSegment{Text: "closing prose"},
	}
	imgs := []*htmlrt.ImageRef{{Seg: top}, {Seg: gal1}, {Seg: gal2}}

	blocks, byRef := splitBlocks(segs, imgs)
	for i, im := range []*widget.ImageSegment{top, gal1, gal2} {
		if byRef[im] == nil {
			t.Errorf("image %d was not mapped to a block", i)
		}
	}
	if byRef[gal1] != byRef[gal2] {
		t.Error("two images in the same list should share one block")
	}
	if byRef[top] == byRef[gal1] {
		t.Error("a top-level image and a list image should be in different blocks")
	}
	// The two prose segments before the list collapse into one image-free block,
	// so: [top][prose×2][list][closing prose] = 4 blocks.
	if len(blocks) != 4 {
		t.Errorf("blocks = %d, want 4", len(blocks))
	}
}
