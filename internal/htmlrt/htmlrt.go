// Package htmlrt turns raw HTML into Fyne rich text. It keeps only document
// structure (headings, paragraphs, emphasis, links, lists, quotes, code, images,
// rules) and drops scripts, styles, embeds, forms and page chrome.
package htmlrt

import (
	"net/url"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// skipped elements never render, nor does anything inside them.
var skipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true,
	atom.Iframe: true, atom.Object: true, atom.Embed: true, atom.Svg: true, atom.Math: true,
	atom.Canvas: true, atom.Form: true, atom.Input: true, atom.Button: true, atom.Select: true,
	atom.Textarea: true, atom.Nav: true, atom.Aside: true, atom.Footer: true, atom.Head: true,
	atom.Link: true, atom.Meta: true, atom.Audio: true, atom.Video: true, atom.Picture: false,
	atom.Dialog: true, atom.Menu: true,
}

var blocks = map[atom.Atom]bool{
	atom.P: true, atom.Div: true, atom.Section: true, atom.Article: true, atom.Main: true,
	atom.Header: true, atom.Figure: true, atom.Figcaption: true, atom.Dl: true, atom.Dt: true,
	atom.Dd: true, atom.Table: true, atom.Tr: true, atom.Address: true, atom.Details: true,
	atom.Summary: true, atom.Body: true, atom.Center: true, atom.Caption: true,
}

// junkPatterns are substrings that, in an element's class/id/role, mark it as
// page furniture rather than article content: related-post rails, share and
// follow bars, newsletter/subscribe prompts, ads, comments and the like. They
// are matched against the lowercased class, id, role and aria-label so such
// blocks are dropped even when they sit inside the chosen <article>/<main>.
// Kept specific to avoid eating real content (e.g. "comment-" not "comment",
// which would catch "commentary").
var junkPatterns = []string{
	"related", "recommend", "read-next", "readnext", "read-more", "readmore",
	"more-from", "morefrom", "more-stories", "morestories", "more-articles",
	"you-might", "youmight", "you-may", "youmaylike", "up-next", "upnext",
	"popular", "trending", "most-read", "mostread", "most-popular",
	"toplist", "articlesbytag", "articles-by-tag", // The Register's related-article rails
	// tagDiv "Newspaper"/"Newsmag" theme chrome (e.g. philenews): the header and
	// footer templates, top/mobile menus, the category/tag link strips above the
	// body, and inline ad slots. The single-post title, featured image and
	// content blocks ("tdb_single_content") are deliberately not matched.
	"td-header", "td-footer", "td-menu-", "mobile-menu", "tdb_header",
	"single_categories", "single_tags", "td-a-ad", "inline_ad",
	"td_flex_block",                             // post-list widgets (related/latest/popular rails)
	"td-is-sticky",                              // the sticky sidebar column beside the article
	"tdm_block_button", "tdm_block_inline_text", // pagebuilder promo blocks (newsletter CTA, "follow us" lines)
	"share", "sharing", "social", "follow-us", "followus",
	"newsletter", "subscribe", "signup", "sign-up", "email-signup", "email-capture",
	"promo", "sponsor", "advert", "adsense", "ad-slot", "adslot", "ad-unit",
	"ad-container", "google-ad",
	"comments", "comment-", "comment_", "disqus", "livefyre", "respond",
	"sidebar", "breadcrumb", "pagination", "pager",
	"cookie", "consent", "gdpr",
	"complementary", "contentinfo", "navigation",
}

// junk reports whether an element looks like page furniture by its class, id,
// role or aria-label.
func junk(n *html.Node) bool {
	var b strings.Builder
	for _, a := range n.Attr {
		switch a.Key {
		case "class", "id", "role", "aria-label", "data-component", "data-testid":
			b.WriteByte(' ')
			b.WriteString(a.Val)
		}
	}
	if b.Len() == 0 {
		return false
	}
	s := strings.ToLower(b.String())
	for _, p := range junkPatterns {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// steadyLink is a hyperlink that ignores mouse-over. The stock widget underlines
// and re-measures its text on hover, which under the reader's scaled theme made
// the text jump size and disturbed the line spacing. Here hover does nothing;
// tapping still opens the URL (inherited from widget.Hyperlink).
type steadyLink struct {
	widget.Hyperlink
}

func (s *steadyLink) MouseIn(*desktop.MouseEvent)    {}
func (s *steadyLink) MouseMoved(*desktop.MouseEvent) {}
func (s *steadyLink) MouseOut()                      {}

// linkSegment renders a link with steadyLink in place of Fyne's hyperlink
// widget. It mirrors widget.HyperlinkSegment's visual (same widget, same padding
// cancellation) so inline links look unchanged — only hover is inert.
type linkSegment struct {
	widget.HyperlinkSegment
}

func (l *linkSegment) Visual() fyne.CanvasObject {
	link := &steadyLink{}
	link.Text = l.Text
	link.URL = l.URL
	link.Alignment = l.Alignment
	link.TextStyle = l.TextStyle
	link.SizeName = l.SizeName
	link.OnTapped = l.OnTapped
	link.ExtendBaseWidget(link)
	return &fyne.Container{Layout: unpadLayout{parent: link}, Objects: []fyne.CanvasObject{link}}
}

func (l *linkSegment) Update(o fyne.CanvasObject) {
	link := o.(*fyne.Container).Objects[0].(*steadyLink)
	link.URL = l.URL
	link.Alignment = l.Alignment
	link.SizeName = l.SizeName
	link.TextStyle = l.TextStyle
	link.OnTapped = l.OnTapped
	link.Refresh()
}

// unpadLayout cancels a text widget's inner padding so inline link text lines up
// with the surrounding rich text (mirrors Fyne's own unpadTextWidgetLayout).
type unpadLayout struct{ parent fyne.Widget }

func (u unpadLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, u.parent)
	o[0].Move(fyne.NewPos(-pad, -pad))
	o[0].Resize(s.Add(fyne.NewSize(pad*2, pad*2)))
}

func (u unpadLayout) MinSize(o []fyne.CanvasObject) fyne.Size {
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, u.parent)
	return o[0].MinSize().Subtract(fyne.NewSize(pad*2, pad*2))
}

// ImageFunc resolves an <img> to a local URI the RichText can show now, or nil
// to skip it. The URI it returns may be a placeholder: the real picture can be
// loaded afterwards into the ImageSegment recorded in Page.Images, so a heavy
// page shows its text before its images have finished downloading.
type ImageFunc func(src *url.URL, alt string) fyne.URI

// ImageRef pairs an image's segment with the source to load into it, letting the
// caller fill images in incrementally once the text is already on screen.
type ImageRef struct {
	Seg *widget.ImageSegment
	Src *url.URL
	Alt string
}

// Page is a converted document.
type Page struct {
	Title    string
	Segments []widget.RichTextSegment
	HasH1    bool
	Images   []*ImageRef
	// GalleryTruncated is set when a photo gallery had slides dropped because
	// their images fell past the image cap, so the reader can say so.
	GalleryTruncated bool
}

// Convert parses a full HTML page. It renders the largest <article>, else <main>,
// else <body> (where top-level <header> is also dropped as site chrome).
func Convert(doc string, base *url.URL, img ImageFunc) (*Page, error) {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return nil, err
	}
	p := &Page{Title: strings.TrimSpace(textOf(find(root, atom.Title)))}
	content := largest(root, atom.Article)
	if content == nil {
		content = find(root, atom.Main)
	}
	c := &conv{base: base, img: img, images: &p.Images}
	if content == nil {
		content = find(root, atom.Body)
		c.dropHeader = true
	}
	if content == nil {
		content = root
	}
	c.walk(content)
	c.flush()
	p.Segments, p.HasH1, p.GalleryTruncated = c.out, c.hasH1, c.galleryCut
	return p, nil
}

// Fragment converts an HTML snippet such as a feed item's content. It returns
// the segments and, like Convert, the images to load into them afterwards.
func Fragment(frag string, base *url.URL, img ImageFunc) ([]widget.RichTextSegment, []*ImageRef) {
	nodes, err := html.ParseFragment(strings.NewReader(frag), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return []widget.RichTextSegment{&widget.TextSegment{Text: frag, Style: widget.RichTextStyleParagraph}}, nil
	}
	var images []*ImageRef
	c := &conv{base: base, img: img, images: &images}
	for _, n := range nodes {
		c.walk(n)
	}
	c.flush()
	return c.out, images
}

// Excerpt returns the first n words of an HTML snippet's visible text,
// followed by an ellipsis if anything was cut.
func Excerpt(frag string, n int) string {
	nodes, err := html.ParseFragment(strings.NewReader(frag), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	var b strings.Builder
	if err != nil {
		b.WriteString(frag)
	}
	for _, nd := range nodes {
		visibleText(nd, &b)
	}
	words := strings.Fields(b.String())
	if len(words) <= n {
		return strings.Join(words, " ")
	}
	return strings.TrimRight(strings.Join(words[:n], " "), ",;:.-–—") + "…"
}

// WordCount returns the number of visible words in an HTML fragment. The reader
// uses it to tell a full syndicated article (worth showing on its own) from a
// short teaser (where a note pointing at the original is more helpful).
func WordCount(frag string) int {
	nodes, err := html.ParseFragment(strings.NewReader(frag), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	var b strings.Builder
	if err != nil {
		b.WriteString(frag)
	}
	for _, nd := range nodes {
		visibleText(nd, &b)
	}
	return len(strings.Fields(b.String()))
}

func visibleText(n *html.Node, b *strings.Builder) {
	if n.Type == html.ElementNode && (skipped[n.DataAtom] || hidden(n)) {
		return
	}
	if n.Type == html.TextNode {
		b.WriteString(n.Data)
	}
	if n.Type == html.ElementNode && (blocks[n.DataAtom] || n.DataAtom == atom.Br || n.DataAtom == atom.Li) {
		b.WriteString(" ")
	}
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		visibleText(ch, b)
	}
	if n.Type == html.ElementNode && blocks[n.DataAtom] {
		b.WriteString(" ")
	}
}

type conv struct {
	base       *url.URL
	img        ImageFunc
	out        []widget.RichTextSegment
	inline     []widget.RichTextSegment
	bold       int
	italic     int
	mono       int
	quote      int
	link       *url.URL
	dropHeader bool
	depth      int
	hasH1      bool
	listItem   bool
	galleryCut bool            // a gallery slide was dropped past the image cap
	seen       map[string]bool // image sources already emitted, to drop duplicates
	images     *[]*ImageRef    // shared collector of images to load after render
}

func (c *conv) style() widget.RichTextStyle {
	return widget.RichTextStyle{
		Inline:       true,
		ColorName:    theme.ColorNameForeground,
		TextStyle:    fyne.TextStyle{Bold: c.bold > 0, Italic: c.italic > 0 || c.quote > 0, Monospace: c.mono > 0},
		QuotingDepth: c.quote,
	}
}

func (c *conv) text(s string) {
	s = collapse(s)
	if s == "" {
		return
	}
	if len(c.inline) == 0 {
		s = strings.TrimLeft(s, " ")
		if s == "" {
			return
		}
	}
	if c.link != nil {
		c.inline = append(c.inline, &linkSegment{widget.HyperlinkSegment{Text: s, URL: c.link, TextStyle: c.style().TextStyle}})
		return
	}
	st := c.style()
	if last, ok := lastText(c.inline); ok && last.Style == st {
		last.Text += s
		return
	}
	c.inline = append(c.inline, &widget.TextSegment{Style: st, Text: s})
}

func lastText(segs []widget.RichTextSegment) (*widget.TextSegment, bool) {
	if len(segs) == 0 {
		return nil, false
	}
	t, ok := segs[len(segs)-1].(*widget.TextSegment)
	return t, ok
}

// flush closes the current paragraph.
func (c *conv) flush() {
	if len(c.inline) == 0 {
		return
	}
	if t, ok := lastText(c.inline); ok {
		t.Text = strings.TrimRight(t.Text, " ")
	}
	if c.listItem {
		// list items hold one ParagraphSegment per paragraph, as Fyne's Markdown renderer does
		c.out = append(c.out, &widget.ParagraphSegment{Texts: c.inline})
	} else {
		// a paragraph is its inline runs followed by a block-level line break
		br := widget.RichTextStyleParagraph
		br.QuotingDepth = c.quote
		c.out = append(c.out, c.inline...)
		c.out = append(c.out, &widget.TextSegment{Style: br})
	}
	c.inline = nil
}

func (c *conv) children(n *html.Node) {
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		c.walk(ch)
	}
}

func (c *conv) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		c.text(n.Data)
		return
	case html.DocumentNode:
		c.children(n)
		return
	case html.ElementNode:
	default:
		return
	}
	a := n.DataAtom
	if skipped[a] || hidden(n) || junk(n) || (a == atom.Header && c.dropHeader && c.depth <= 2) {
		return
	}
	c.depth++
	defer func() { c.depth-- }()

	switch a {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		c.flush()
		t := collapse(textOf(n))
		if t = strings.TrimSpace(t); t != "" {
			st := widget.RichTextStyleSubHeading
			if a == atom.H1 || a == atom.H2 {
				st = widget.RichTextStyleHeading
			}
			if a == atom.H1 {
				c.hasH1 = true
			}
			st.Inline = true
			c.out = append(c.out, &widget.TextSegment{Style: st, Text: t}, &widget.TextSegment{Style: widget.RichTextStyleParagraph})
		}
	case atom.Br:
		c.flush()
	case atom.Hr:
		c.flush()
		c.out = append(c.out, &widget.SeparatorSegment{})
	case atom.Pre:
		c.flush()
		code := strings.Trim(textOf(n), "\n")
		if strings.TrimSpace(code) != "" {
			c.out = append(c.out, &widget.CodeBlockSegment{Text: code})
		}
	case atom.Strong, atom.B:
		c.bold++
		c.children(n)
		c.bold--
	case atom.Em, atom.I, atom.Cite, atom.Dfn:
		c.italic++
		c.children(n)
		c.italic--
	case atom.Code, atom.Kbd, atom.Samp, atom.Tt, atom.Var:
		c.mono++
		c.children(n)
		c.mono--
	case atom.A:
		prev := c.link
		if u := c.resolve(attr(n, "href")); u != nil && (u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto") {
			c.link = u
		}
		c.children(n)
		c.link = prev
	case atom.Ul, atom.Ol:
		c.flush()
		if !c.galleryList(n) {
			list := &widget.ListSegment{Ordered: a == atom.Ol}
			for li := n.FirstChild; li != nil; li = li.NextSibling {
				if li.Type != html.ElementNode || li.DataAtom != atom.Li {
					continue
				}
				sub := &conv{base: c.base, img: c.img, quote: c.quote, listItem: true, images: c.images}
				sub.children(li)
				sub.flush()
				list.Items = append(list.Items, sub.out...)
			}
			if len(list.Items) > 0 {
				c.out = append(c.out, list)
			}
		}
	case atom.Blockquote:
		c.flush()
		c.quote++
		c.children(n)
		c.flush()
		c.quote--
	case atom.Img:
		if c.img == nil {
			return
		}
		u := c.resolve(attr(n, "src"))
		if u == nil {
			return
		}
		if c.seen == nil {
			c.seen = map[string]bool{}
		}
		if c.seen[u.String()] {
			return // same image already shown (e.g. stacked responsive/hero copies)
		}
		alt := attr(n, "alt")
		if uri := c.img(u, alt); uri != nil {
			c.seen[u.String()] = true
			c.flush()
			seg := &widget.ImageSegment{Source: uri, Title: alt, Alignment: fyne.TextAlignCenter}
			c.out = append(c.out, seg)
			if c.images != nil {
				*c.images = append(*c.images, &ImageRef{Seg: seg, Src: u, Alt: alt})
			}
		}
	case atom.Td, atom.Th:
		if len(c.inline) > 0 {
			c.text(" · ")
		}
		c.children(n)
	case atom.Li: // stray <li> outside a list
		c.flush()
		c.children(n)
		c.flush()
	default:
		if blocks[a] {
			c.flush()
			c.children(n)
			c.flush()
			return
		}
		c.children(n)
	}
}

// galleryList renders a photo gallery — a <ul>/<ol> whose items carry images,
// as photo-essay sites like Vogue mark up each slide — as a flat run of image +
// caption blocks instead of a bulleted list (bullets beside full-width photos
// look wrong, and the images end up nested where the reader can't stream them
// well). Each <li> with an image that loaded is emitted flat; a slide whose
// image was dropped past the cap is skipped rather than left as orphaned caption
// text, with c.galleryCut recording that a reader note is warranted. It returns
// false for a list with no images, so the caller renders a normal bulleted list.
func (c *conv) galleryList(ul *html.Node) bool {
	gallery := false
	for li := ul.FirstChild; li != nil; li = li.NextSibling {
		if li.Type == html.ElementNode && li.DataAtom == atom.Li && find(li, atom.Img) != nil {
			gallery = true
			break
		}
	}
	if !gallery {
		return false
	}
	if c.seen == nil {
		c.seen = map[string]bool{}
	}
	for li := ul.FirstChild; li != nil; li = li.NextSibling {
		if li.Type != html.ElementNode || li.DataAtom != atom.Li {
			continue
		}
		hadImg := find(li, atom.Img) != nil
		before := len(*c.images)
		sub := &conv{base: c.base, img: c.img, quote: c.quote, images: c.images, seen: c.seen}
		sub.children(li)
		sub.flush()
		if hadImg && len(*c.images) == before {
			c.galleryCut = true // image dropped past the cap: skip the orphaned slide
			continue
		}
		c.out = append(c.out, sub.out...)
	}
	return true
}

func (c *conv) resolve(ref string) *url.URL {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(strings.ToLower(ref), "javascript:") || strings.HasPrefix(ref, "data:") {
		return nil
	}
	u, err := url.Parse(ref)
	if err != nil {
		return nil
	}
	if c.base != nil {
		u = c.base.ResolveReference(u)
	}
	return u
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hidden(n *html.Node) bool {
	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "aria-hidden":
			if a.Val == "true" {
				return true
			}
		case "style":
			s := strings.ReplaceAll(strings.ToLower(a.Val), " ", "")
			if strings.Contains(s, "display:none") || strings.Contains(s, "visibility:hidden") {
				return true
			}
		}
	}
	return false
}

func textOf(n *html.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		if n.Type == html.ElementNode && (skipped[n.DataAtom] && n.DataAtom != atom.Head || hidden(n)) {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && n.DataAtom == atom.Br {
			b.WriteString("\n")
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			rec(ch)
		}
	}
	rec(n)
	return b.String()
}

func collapse(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
		}
		space = false
		b.WriteRune(r)
	}
	if space {
		b.WriteByte(' ')
	}
	return b.String()
}

func find(n *html.Node, a atom.Atom) *html.Node {
	if n.Type == html.ElementNode && n.DataAtom == a {
		return n
	}
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		if f := find(ch, a); f != nil {
			return f
		}
	}
	return nil
}

// largest returns the element of this kind with the most visible text.
func largest(root *html.Node, a atom.Atom) *html.Node {
	var best *html.Node
	bestLen := 0
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == a {
			if l := len(strings.TrimSpace(collapse(textOf(n)))); l > bestLen {
				best, bestLen = n, l
			}
			return
		}
		for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
			rec(ch)
		}
	}
	rec(root)
	return best
}
