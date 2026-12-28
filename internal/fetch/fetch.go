// Package fetch downloads feeds, discovers a feed from a site's home page,
// fetches site icons (Apple touch icon first, then favicon) and article pages.
package fetch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // registers GIF decoding
	_ "image/jpeg" // registers JPEG decoding
	_ "image/png"  // registers PNG decoding
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/fyne-io/image/ico" // registers .ico decoding
	"github.com/mmcdole/gofeed"
	_ "golang.org/x/image/webp" // registers WebP decoding
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/heyjdp/stillwater/internal/cache"
	"github.com/heyjdp/stillwater/internal/htmlrt"
	"github.com/heyjdp/stillwater/internal/store"
)

const (
	maxPage  = 5 << 20
	maxImage = 8 << 20
	// ExcerptWords is how many words a card shows.
	ExcerptWords = 80

	// userAgent identifies us as an ordinary desktop browser. Many publishers
	// (The Atlantic, philenews and others) sit behind Cloudflare, which blocks
	// requests whose User-Agent names a bot — so a self-identifying string meant
	// the reader couldn't fetch pages the user can read in their own browser.
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15"
	// acceptHeader mirrors what a browser sends, which Cloudflare also checks.
	acceptHeader     = "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/png,*/*;q=0.8"
	acceptLangHeader = "en-US,en;q=0.9"
)

// Client fetches things. The zero value is not usable; use New.
type Client struct {
	HTTP  *http.Client
	cache *cache.Cache
}

// New returns a client with sensible timeouts. Icons and images are cached
// under cacheDir, owned by internal/cache.
func New(cacheDir string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 20 * time.Second}, cache: cache.New(cacheDir)}
}

// Cache is the icon/image cache this client writes through; the reader shares
// it (for the image-loading placeholder).
func (c *Client) Cache() *cache.Cache { return c.cache }

// setBrowserHeaders makes a request look like an ordinary desktop browser, which
// Cloudflare-fronted publishers require (a bot-named UA is 403'd). Keep no
// personal data here.
func setBrowserHeaders(req *http.Request) {
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("Accept-Language", acceptLangHeader)
}

func (c *Client) get(ctx context.Context, u string, limit int64) ([]byte, string, *url.URL, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", nil, err
	}
	setBrowserHeaders(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	return b, resp.Header.Get("Content-Type"), resp.Request.URL, err
}

// Discover takes whatever the user typed (a feed URL or a site URL) and returns
// a subscribed-ready feed with its first batch of items.
func (c *Client) Discover(ctx context.Context, raw string) (*store.Feed, []*store.Item, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	body, _, final, err := c.get(ctx, raw, maxPage)
	if err != nil {
		return nil, nil, err
	}
	if f, err := gofeed.NewParser().ParseString(string(body)); err == nil {
		return c.build(final.String(), f)
	}
	// Not a feed: look for <link rel="alternate" type="application/rss+xml"> on the page.
	cands := alternates(body, final)
	for _, p := range []string{"/feed", "/rss", "/feed.xml", "/atom.xml", "/index.xml", "/rss.xml"} {
		cands = append(cands, final.ResolveReference(&url.URL{Path: p}).String())
	}
	for _, u := range cands {
		b, _, fu, err := c.get(ctx, u, maxPage)
		if err != nil {
			continue
		}
		if f, err := gofeed.NewParser().ParseString(string(b)); err == nil {
			return c.build(fu.String(), f)
		}
	}
	return nil, nil, errors.New("no RSS or Atom feed found at " + raw)
}

func (c *Client) build(feedURL string, f *gofeed.Feed) (*store.Feed, []*store.Item, error) {
	site := f.Link
	if site == "" {
		if u, err := url.Parse(feedURL); err == nil {
			site = u.Scheme + "://" + u.Host + "/"
		}
	}
	title := strings.TrimSpace(f.Title)
	if title == "" {
		title = site
	}
	return &store.Feed{URL: feedURL, SiteURL: site, Title: title}, Items(f), nil
}

// FetchCond downloads a feed using a conditional GET: the caller passes the
// ETag and Last-Modified from the previous fetch, replayed as If-None-Match and
// If-Modified-Since. If the server replies 304 Not Modified it returns
// notModified=true and no items (the validators are echoed back unchanged);
// otherwise it returns the parsed items and the fresh validators to store.
func (c *Client) FetchCond(ctx context.Context, feedURL, etag, lastMod string) (items []*store.Item, newETag, newLastMod string, notModified bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, "", "", false, err
	}
	setBrowserHeaders(req)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastMod != "" {
		req.Header.Set("If-Modified-Since", lastMod)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", "", false, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotModified {
		return nil, etag, lastMod, true, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", "", false, fmt.Errorf("%s: %s", feedURL, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPage))
	if err != nil {
		return nil, "", "", false, err
	}
	f, err := gofeed.NewParser().ParseString(string(body))
	if err != nil {
		return nil, "", "", false, err
	}
	return Items(f), resp.Header.Get("ETag"), resp.Header.Get("Last-Modified"), false, nil
}

// Items converts parsed feed entries, computing the 80-word card excerpt.
func Items(f *gofeed.Feed) []*store.Item {
	out := make([]*store.Item, 0, len(f.Items))
	for _, it := range f.Items {
		content := it.Content
		if content == "" {
			content = it.Description
		}
		id := it.GUID
		if id == "" {
			id = it.Link
		}
		if id == "" {
			id = it.Title
		}
		si := &store.Item{
			GUID: id, Title: strings.TrimSpace(it.Title), Link: it.Link, Content: content,
			Excerpt: htmlrt.Excerpt(content, ExcerptWords),
		}
		if it.PublishedParsed != nil {
			si.Published = *it.PublishedParsed
		} else if it.UpdatedParsed != nil {
			si.Published = *it.UpdatedParsed
		}
		if si.Title == "" {
			si.Title = htmlrt.Excerpt(content, 10)
		}
		out = append(out, si)
	}
	return out
}

func alternates(page []byte, base *url.URL) []string {
	var out []string
	for _, l := range links(page) {
		if l.rel["alternate"] && (strings.Contains(l.typ, "rss") || strings.Contains(l.typ, "atom") || strings.Contains(l.typ, "feed+json")) {
			if u, err := base.Parse(l.href); err == nil {
				out = append(out, u.String())
			}
		}
	}
	return out
}

type linkTag struct {
	rel   map[string]bool
	typ   string
	href  string
	sizes string
}

func links(page []byte) []linkTag {
	var out []linkTag
	z := html.NewTokenizer(bytes.NewReader(page))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			return out
		}
		if tt != html.StartTagToken && tt != html.SelfClosingTagToken {
			continue
		}
		t := z.Token()
		if t.DataAtom == atom.Body {
			return out
		}
		if t.DataAtom != atom.Link {
			continue
		}
		l := linkTag{rel: map[string]bool{}}
		for _, a := range t.Attr {
			switch strings.ToLower(a.Key) {
			case "rel":
				for _, r := range strings.Fields(strings.ToLower(a.Val)) {
					l.rel[r] = true
				}
			case "type":
				l.typ = strings.ToLower(a.Val)
			case "href":
				l.href = a.Val
			case "sizes":
				l.sizes = strings.ToLower(a.Val)
			}
		}
		out = append(out, l)
	}
}

func sizeOf(s string) int {
	best := 0
	for _, part := range strings.Fields(s) {
		if part == "any" {
			return 1 << 20
		}
		if w, _, ok := strings.Cut(part, "x"); ok {
			if n, err := strconv.Atoi(w); err == nil && n > best {
				best = n
			}
		}
	}
	return best
}

// IconCandidates lists icon URLs in preference order: Apple touch icons
// (largest first), then other declared icons (largest first), then the
// conventional /apple-touch-icon.png and /favicon.ico.
func IconCandidates(page []byte, base *url.URL) []string {
	type cand struct {
		u     string
		apple bool
		size  int
	}
	var cs []cand
	for _, l := range links(page) {
		apple := l.rel["apple-touch-icon"] || l.rel["apple-touch-icon-precomposed"]
		if !apple && !l.rel["icon"] {
			continue
		}
		if u, err := base.Parse(l.href); err == nil && l.href != "" {
			sz := sizeOf(l.sizes)
			if apple && sz == 0 {
				sz = 180 // Apple's default size
			}
			cs = append(cs, cand{u.String(), apple, sz})
		}
	}
	sort.SliceStable(cs, func(i, j int) bool {
		if cs[i].apple != cs[j].apple {
			return cs[i].apple
		}
		return cs[i].size > cs[j].size
	})
	var out []string
	seen := map[string]bool{}
	add := func(u string) {
		if !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	for _, c := range cs {
		add(c.u)
	}
	for _, p := range []string{"/apple-touch-icon.png", "/apple-touch-icon-precomposed.png", "/favicon.ico"} {
		add(base.ResolveReference(&url.URL{Path: p}).String())
	}
	return out
}

// Icon finds, downloads and caches the site's icon. It returns the cached file path.
func (c *Client) Icon(ctx context.Context, siteURL string) (string, error) {
	base, err := url.Parse(siteURL)
	if err != nil {
		return "", err
	}
	page, _, final, err := c.get(ctx, siteURL, maxPage)
	if err == nil {
		base = final
	} else {
		page = nil
		base = &url.URL{Scheme: base.Scheme, Host: base.Host, Path: "/"}
	}
	for _, u := range IconCandidates(page, base) {
		b, typ, _, err := c.get(ctx, u, maxImage)
		if err != nil || len(b) == 0 {
			continue
		}
		if strings.Contains(typ, "svg") || bytes.Contains(b[:min(len(b), 512)], []byte("<svg")) {
			return c.cache.PutIconSVG(base.Host, b)
		}
		img, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			continue
		}
		return c.cache.PutIconPNG(base.Host, img)
	}
	return "", errors.New("no icon found for " + siteURL)
}

// Page downloads an article page's raw HTML.
func (c *Client) Page(ctx context.Context, link string) (string, *url.URL, error) {
	b, _, final, err := c.get(ctx, link, maxPage)
	if err != nil {
		return "", nil, err
	}
	return string(b), final, nil
}

// Image downloads an inline article image, scales it to at most maxW pixels
// wide and caches it as PNG (Fyne's RichText shows images at their natural size).
func (c *Client) Image(ctx context.Context, src string, maxW int) (string, error) {
	if p, ok := c.cache.ImagePath(src); ok {
		return p, nil
	}
	b, _, _, err := c.get(ctx, src, maxImage)
	if err != nil {
		return "", err
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	return c.cache.PutImage(src, img, maxW)
}
