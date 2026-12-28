package htmlrt

import (
	"net/url"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

const page = `<!doctype html><html><head><title>T</title><script>alert(1)</script><style>p{}</style></head>
<body><header>SITE HEADER</header><nav>Home | About</nav>
<article><h1>Post title</h1><p>Hello <b>bold</b> and <a href="/x">a link</a>.<script>evil()</script></p>
<p style="display:none">hidden para</p>
<ul><li>one</li><li>two <code>x</code></li></ul>
<blockquote><p>quoted</p></blockquote>
<pre>func main() {
    fmt.Println("hi")
}</pre>
<img src="pic.png" alt="A picture">
<iframe src="https://ads.example"></iframe><form><input value="no"></form>
</article><footer>FOOTER</footer></body></html>`

func plain(segs []widget.RichTextSegment) string {
	var b strings.Builder
	for _, s := range segs {
		switch v := s.(type) {
		case *widget.ParagraphSegment:
			b.WriteString(plain(v.Texts))
		case *widget.ListSegment:
			b.WriteString(plain(v.Items))
		case *widget.HyperlinkSegment:
			b.WriteString("[" + v.Text + "](" + v.URL.String() + ")")
		default:
			b.WriteString(s.Textual())
		}
		b.WriteString("|")
	}
	return b.String()
}

func TestConvert(t *testing.T) {
	base, _ := url.Parse("https://blog.example/posts/1")
	var imgs []string
	p, err := Convert(page, base, func(u *url.URL, _ string) fyne.URI {
		imgs = append(imgs, u.String())
		return storage.NewFileURI("/tmp/x.png")
	})
	if err != nil {
		t.Fatal(err)
	}
	got := plain(p.Segments)
	for _, want := range []string{"Post title", "Hello ", "bold", "[a link](https://blog.example/x)", "one", "quoted", `fmt.Println("hi")`, "Image A picture"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	for _, bad := range []string{"alert", "evil", "hidden para", "SITE HEADER", "Home", "FOOTER", "no"} {
		if strings.Contains(got, bad) {
			t.Errorf("should drop %q: %s", bad, got)
		}
	}
	if !p.HasH1 || p.Title != "T" || len(imgs) != 1 || imgs[0] != "https://blog.example/posts/pic.png" {
		t.Errorf("meta: %+v %v", p, imgs)
	}
}

func TestConvertDropsJunkSections(t *testing.T) {
	const junkPage = `<!doctype html><html><head><title>J</title></head><body>
<article>
<h1>Real title</h1>
<p>Real body paragraph that should stay.</p>
<div class="related-posts"><h3>Related</h3><ul><li>Other thing you may like</li></ul></div>
<section id="comments"><p>A reader comment to drop.</p></section>
<div class="newsletter-signup"><p>Subscribe to our newsletter today.</p></div>
<ul class="social-share"><li>Tweet this</li></ul>
<div role="complementary"><p>Sidebar promo junk.</p></div>
<p>Another real paragraph at the end.</p>
</article></body></html>`
	p, err := Convert(junkPage, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := plain(p.Segments)
	for _, want := range []string{"Real title", "Real body paragraph", "Another real paragraph"} {
		if !strings.Contains(got, want) {
			t.Errorf("dropped real content %q: %s", want, got)
		}
	}
	for _, bad := range []string{"Other thing you may like", "reader comment", "Subscribe", "Tweet this", "Sidebar promo"} {
		if strings.Contains(got, bad) {
			t.Errorf("should drop junk %q: %s", bad, got)
		}
	}
}

func TestConvertDropsRegisterToplist(t *testing.T) {
	// The Register puts a related-article rail (<ul>) at the top of the body.
	const regPage = `<!doctype html><html><head><title>R</title></head><body>
<article><section class="main article"><h1>Real headline</h1>
<div class="bodytext">
<div class="column articlesByTag toplist desktop-floatRight"><div class="content"><ul>
<li><a href="/a">OVHcloud workers turn up the heat</a></li>
<li><a href="/b">Democrats want AI datacenters to pay</a></li>
</ul></div></div>
<p>The actual first paragraph of the story.</p>
<p>The second paragraph of the story.</p>
</div></section></article></body></html>`
	p, err := Convert(regPage, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := plain(p.Segments)
	for _, want := range []string{"Real headline", "actual first paragraph", "second paragraph"} {
		if !strings.Contains(got, want) {
			t.Errorf("dropped real content %q: %s", want, got)
		}
	}
	for _, bad := range []string{"OVHcloud", "Democrats want"} {
		if strings.Contains(got, bad) {
			t.Errorf("should drop the toplist rail %q: %s", bad, got)
		}
	}
}

func TestConvertDropsTagDivChrome(t *testing.T) {
	// tagDiv "Newspaper" theme single-post shape (e.g. philenews): header and
	// footer templates, a sticky sidebar with a post-list "flex block", and
	// pagebuilder promo blocks all surround a tdb_single_content body.
	const tdPage = `<!doctype html><html><head><title>P</title></head><body>
<div class="td-header-template-wrap"><div class="tdb_header_menu"><ul><li>WEATHER</li><li>About Us</li></ul></div></div>
<div class="td-menu-background"></div>
<div class="td-mobile-content"><div class="menu-mobile-menu-container"><ul><li>Home</li></ul></div></div>
<article class="tdb_templates">
<div class="td_block_wrap tdb_single_categories"><a href="/c">LOCAL</a></div>
<div class="td_block_wrap tdb_single_tags"><a href="/t">tagword</a></div>
<div class="td_block_wrap tdb_title"><h1>The real headline</h1></div>
<div class="vc_column tdi_91 td-pb-span4 td-is-sticky"><div class="td_block_wrap td_flex_block_1"><h4>Relevant News</h4><ul><li><a href="/x">Some other story</a></li></ul></div></div>
<div class="vc_column tdi_94 td-pb-span4">
<div class="td_block_wrap tdb_single_content article_content">
<p>The actual body of the article is here.</p>
<div class="td-a-ad" id="id_inline_ad0">AdvertisementText</div>
<p>A second body paragraph follows.</p>
</div>
<div class="tdm_block_button"><a>Subscribe to our Newsletter</a></div>
<div class="tdm_block_inline_text"><p>Follow us on Google News</p></div>
</div>
</article>
<div class="td-footer-template-wrap"><p>Privacy Policy</p></div>
</body></html>`
	p, err := Convert(tdPage, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := plain(p.Segments)
	for _, want := range []string{"The real headline", "actual body of the article", "second body paragraph"} {
		if !strings.Contains(got, want) {
			t.Errorf("dropped real content %q: %s", want, got)
		}
	}
	for _, bad := range []string{"WEATHER", "About Us", "Home", "LOCAL", "tagword", "Relevant News", "Some other story", "AdvertisementText", "Newsletter", "Google News", "Privacy Policy"} {
		if strings.Contains(got, bad) {
			t.Errorf("should drop theme chrome %q: %s", bad, got)
		}
	}
}

// TestLinksUseWrappableHyperlinkSegment checks that a link renders as the stock
// *widget.HyperlinkSegment. That concrete type matters: RichText word-wraps only
// *TextSegment and *HyperlinkSegment, so a long link breaks across lines instead
// of running off the side of the reader page (a custom wrapper type renders as
// one atomic inline object that never wraps).
func TestLinksUseWrappableHyperlinkSegment(t *testing.T) {
	// A deliberately long link: if it did not wrap it would overflow the page.
	const linkPage = `<!doctype html><html><head><title>L</title></head><body>
<article><p>See <a href="/more/this/is/a/very/long/path/that/must/wrap/across/several/lines">the details page with a long visible label</a> here.</p></article></body></html>`
	base, _ := url.Parse("https://example.net/post/")
	p, err := Convert(linkPage, base, nil)
	if err != nil {
		t.Fatal(err)
	}
	var link *widget.HyperlinkSegment
	var walk func(segs []widget.RichTextSegment)
	walk = func(segs []widget.RichTextSegment) {
		for _, s := range segs {
			switch v := s.(type) {
			case *widget.HyperlinkSegment:
				link = v
			case *widget.ParagraphSegment:
				walk(v.Texts)
			}
		}
	}
	walk(p.Segments)
	if link == nil {
		t.Fatal("no *widget.HyperlinkSegment found; a link that is not this type will not wrap")
	}
	if link.URL == nil || link.URL.String() != "https://example.net/more/this/is/a/very/long/path/that/must/wrap/across/several/lines" {
		t.Fatalf("link URL = %v, want the resolved long path", link.URL)
	}
	if !link.Inline() {
		t.Error("a link inside a paragraph should be inline so it flows with the surrounding text")
	}
}

func TestConvertCollectsImagesForLazyLoad(t *testing.T) {
	// Convert should render text with placeholders and hand back the images to
	// load afterwards, without downloading anything itself.
	const imgPage = `<!doctype html><html><head><title>I</title></head><body>
<article><h1>Title</h1>
<p>Intro paragraph.</p>
<img src="/a.jpg" alt="first"/>
<p>Middle paragraph.</p>
<img src="/b.jpg" alt="second"/>
</article></body></html>`
	base, _ := url.Parse("https://example.net/post/")
	placeholder := storage.NewFileURI("/tmp/ph.png")
	p, err := Convert(imgPage, base, func(_ *url.URL, _ string) fyne.URI { return placeholder })
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Images) != 2 {
		t.Fatalf("want 2 image refs, got %d", len(p.Images))
	}
	wantSrc := []string{"https://example.net/a.jpg", "https://example.net/b.jpg"}
	wantAlt := []string{"first", "second"}
	for i, ref := range p.Images {
		if ref.Src.String() != wantSrc[i] {
			t.Errorf("image %d src = %q, want %q", i, ref.Src, wantSrc[i])
		}
		if ref.Alt != wantAlt[i] {
			t.Errorf("image %d alt = %q, want %q", i, ref.Alt, wantAlt[i])
		}
		if ref.Seg.Source != placeholder {
			t.Errorf("image %d should start on the placeholder, got %v", i, ref.Seg.Source)
		}
		// The recorded segment must be the one actually in the document.
		var found bool
		for _, s := range p.Segments {
			if s == ref.Seg {
				found = true
			}
		}
		if !found {
			t.Errorf("image %d segment is not in the rendered segments", i)
		}
	}
	if got := plain(p.Segments); !strings.Contains(got, "Intro paragraph") || !strings.Contains(got, "Middle paragraph") {
		t.Errorf("text should render immediately: %s", got)
	}
}

func TestConvertDedupesRepeatedImages(t *testing.T) {
	// dynomight stacks several identical <img> copies (a CSS hero effect); the
	// reader should render the image only once.
	const heroPage = `<!doctype html><html><head><title>H</title></head><body>
<article><header><div class="hero-container">
<img class="hero-img" src="/img/hero.jpg" alt=""/>
<img class="hero-img" src="/img/hero.jpg" alt=""/>
<img class="hero-img" src="/img/hero.jpg" alt=""/>
</div><h1>Title</h1></header>
<p>Body <img src="/img/other.jpg" alt="other"/> with a second, distinct image.</p>
</article></body></html>`
	base, _ := url.Parse("https://example.net/post/")
	var calls int
	p, err := Convert(heroPage, base, func(_ *url.URL, _ string) fyne.URI {
		calls++
		return storage.NewFileURI("/tmp/x.png")
	})
	if err != nil {
		t.Fatal(err)
	}
	var images int
	for _, seg := range p.Segments {
		if _, ok := seg.(*widget.ImageSegment); ok {
			images++
		}
	}
	if images != 2 {
		t.Errorf("want 2 images (deduped hero + distinct), got %d", images)
	}
	if calls != 2 {
		t.Errorf("want image resolver called twice, got %d", calls)
	}
}

func TestExcerpt(t *testing.T) {
	long := "<p>" + strings.Repeat("word ", 300) + "</p><script>x y z</script>"
	e := Excerpt(long, 180)
	if n := len(strings.Fields(e)); n != 180 || !strings.HasSuffix(e, "…") {
		t.Fatalf("got %d words, %q", n, e[len(e)-10:])
	}
	if e := Excerpt("<p>Short <b>post</b>.</p><script>hidden()</script>", 180); e != "Short post." {
		t.Fatalf("short: %q", e)
	}
}

func TestWordCount(t *testing.T) {
	if n := WordCount("<p>one two three</p>"); n != 3 {
		t.Errorf("plain paragraph: got %d, want 3", n)
	}
	// Scripts/styles are not visible text and must not be counted.
	if n := WordCount("<p>one two</p><script>a b c d e</script>"); n != 2 {
		t.Errorf("script content should not count: got %d, want 2", n)
	}
	if n := WordCount(""); n != 0 {
		t.Errorf("empty: got %d, want 0", n)
	}
}

// A photo gallery (a <ul> whose items carry images) must render as a flat run of
// image + caption blocks, not a bulleted ListSegment — and slides whose image is
// dropped past the cap are skipped, not left as orphaned caption text. Regression
// for a 98-slide Vogue gallery that rendered bullets beside photos and dumped the
// over-cap slides' captions as a wall of text.
func TestConvertFlattensGalleryAndSkipsCappedSlides(t *testing.T) {
	const page = `<!doctype html><html><head><title>G</title></head><body>
<article><h1>Wedding</h1><p>Intro.</p>
<ul>
<li><img src="/1.jpg" alt="a"/><div>Photo: X</div><div>1/3</div><p>First caption.</p></li>
<li><img src="/2.jpg" alt="b"/><div>Photo: X</div><div>2/3</div><p>Second caption.</p></li>
<li><img src="/3.jpg" alt="c"/><div>Photo: X</div><div>3/3</div><p>Third caption.</p></li>
</ul></article></body></html>`
	base, _ := url.Parse("https://example.net/g/")
	ph := storage.NewFileURI("/tmp/ph.png")

	// Cap at 2 images: the third slide must be skipped and GalleryTruncated set.
	n := 0
	p, err := Convert(page, base, func(_ *url.URL, _ string) fyne.URI {
		if n >= 2 {
			return nil
		}
		n++
		return ph
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range p.Segments {
		if _, ok := s.(*widget.ListSegment); ok {
			t.Fatal("a gallery should be flattened, not rendered as a bulleted list")
		}
	}
	if len(p.Images) != 2 {
		t.Fatalf("image cap should hold at 2, got %d", len(p.Images))
	}
	if !p.GalleryTruncated {
		t.Error("GalleryTruncated should be set when a slide is dropped past the cap")
	}
	got := plain(p.Segments)
	if !strings.Contains(got, "First caption") || !strings.Contains(got, "Second caption") {
		t.Errorf("shown slides' captions should render: %s", got)
	}
	if strings.Contains(got, "Third caption") {
		t.Errorf("the capped slide's orphaned caption should be dropped: %s", got)
	}
}

// A normal bulleted list (no images) is unaffected by the gallery path.
func TestConvertKeepsPlainListBulleted(t *testing.T) {
	const page = `<!doctype html><html><head><title>L</title></head><body>
<article><h1>T</h1><ul><li>one</li><li>two</li></ul></article></body></html>`
	base, _ := url.Parse("https://example.net/")
	p, err := Convert(page, base, func(_ *url.URL, _ string) fyne.URI { return nil })
	if err != nil {
		t.Fatal(err)
	}
	var lists int
	for _, s := range p.Segments {
		if _, ok := s.(*widget.ListSegment); ok {
			lists++
		}
	}
	if lists != 1 {
		t.Fatalf("a plain list should stay one ListSegment, got %d", lists)
	}
}
