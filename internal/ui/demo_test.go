package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/fyne-io/image/ico"

	"github.com/heyjdp/stillwater/internal/fetch"
	"github.com/heyjdp/stillwater/internal/store"
)

// A fake web: each site is its own server so /favicon.ico etc. resolve per host.

type site struct {
	name, category string
	icon           string // "touch", "ico" or "" (no icon -> letter tile)
	bg             color.NRGBA
	shape          string
	opens          int
	fresh          bool // items first seen after the baseline -> blue ball
	posts          []post
}

type post struct{ title, lede string }

var filler = []string{
	"The interesting part is not the headline result but the method behind it. Each step is small enough to try at home, and each one teaches something about how the pieces fit together. We start with the simplest version that could possibly work, measure it honestly, and only then reach for anything clever.",
	"Readers wrote in with plenty of questions after last week's post, so this one goes slower and shows the working. Where a shortcut exists we point it out, and where the shortcut quietly costs accuracy we say that too. Nothing here needs special equipment beyond patience and a notebook.",
	"A few caveats before you dive in. Results vary with conditions, and the numbers below come from a single run rather than a careful study. Treat them as a starting point for your own experiments, not as a verdict. If you repeat the exercise, we would love to hear what you find and where it differs.",
	"Finally, a note on sources. Everything referenced is linked inline, and the longer background reading is collected at the end. Some of it is dense, but the first two pieces are friendly introductions that reward an evening with a cup of tea and no distractions.",
}

func body(p post) string {
	return "<p>" + p.lede + "</p><p>" + strings.Join(filler, "</p><p>") + "</p>"
}

var sites = []*site{
	{"Orbital Notes", "Science", "touch", color.NRGBA{0x1F, 0x3A, 0x8A, 0xFF}, "planet", 6, true, []post{
		{"The Geminids peak tonight: where to look", "Up to 120 meteors an hour under dark skies. Face east after ten and give your eyes twenty minutes to adapt."},
		{"Saturn's rings are tilting edge-on", "This season the rings nearly vanish from our point of view. Here is the geometry behind the disappearing act."},
	}},
	{"Bench & Beaker", "Science", "touch", color.NRGBA{0x7B, 0x4D, 0xD6, 0xFF}, "triangle", 1, false, []post{
		{"A cheap spectrometer from a DVD and a cardboard tube", "Diffraction gratings are everywhere. This weekend build resolves sodium lines surprisingly well."},
		{"Why your sourdough starter smells like nail polish", "Ethyl acetate, hungry yeast and what feeding ratios actually change."},
	}},
	{"Systems Journal", "Tech", "touch", color.NRGBA{0x00, 0x8E, 0xB3, 0xFF}, "bars", 0, true, []post{
		{"Lazy feed parsing with range-over-func iterators", "Stream items to the UI as they parse, so huge feeds no longer block the first paint."},
	}},
	{"Quiet Pixels", "Tech", "ico", color.NRGBA{0xE0, 0x6C, 0x2F, 0xFF}, "checker", 4, false, []post{
		{"Designing icons that survive at 16 pixels", "Most favicons are shrunk logos. The good ones are redrawn for the grid."},
	}},
	{"Slow Reading Club", "Writing", "", color.NRGBA{}, "", 0, true, []post{
		{"The case for plain-text newsletters", "Faster to load, easier to archive, and they look fine in every reader."},
	}},
	{"Field & Fern", "", "touch", color.NRGBA{0x2E, 0x8B, 0x57, 0xFF}, "planet", 2, false, []post{
		{"Winter buds: identifying trees without leaves", "Opposite or alternate? Scaly or naked? Five questions narrow almost any twig to a genus."},
	}},
}

func drawIcon(bg color.NRGBA, shape string, n int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	c := float64(n) / 2
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			col := bg
			white := false
			switch shape {
			case "planet":
				d := math.Hypot(fx-c, fy-c)
				ring := math.Abs((fy-c)-(fx-c)*0.35) < float64(n)*0.04 && d < float64(n)*0.42
				white = d < float64(n)*0.22 || ring
			case "triangle":
				white = fy > float64(n)*0.25 && fy < float64(n)*0.75 && math.Abs(fx-c) < (fy-float64(n)*0.25)*0.6
			case "bars":
				for i, h := range []float64{0.3, 0.5, 0.4} {
					x0 := float64(n)*0.22 + float64(i)*float64(n)*0.2
					if fx > x0 && fx < x0+float64(n)*0.13 && fy > float64(n)*(0.78-h) && fy < float64(n)*0.78 {
						white = true
					}
				}
			case "checker":
				white = (x*4/n+y*4/n)%2 == 0
			}
			if white {
				col = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
			}
			img.Set(x, y, col)
		}
	}
	return img
}

func banner(w, h int, a, b color.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w)
			wave := math.Sin(float64(x)/90+float64(y)/140) * 0.15
			t = math.Max(0, math.Min(1, t+wave))
			img.Set(x, y, color.NRGBA{uint8(float64(a.R)*(1-t) + float64(b.R)*t), uint8(float64(a.G)*(1-t) + float64(b.G)*t), uint8(float64(a.B)*(1-t) + float64(b.B)*t), 0xFF})
		}
	}
	return img
}

func encode(img image.Image, f func(*bytes.Buffer, image.Image) error) []byte {
	var b bytes.Buffer
	_ = f(&b, img)
	return b.Bytes()
}

func serve(t *testing.T, s *site, now time.Time) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			links := `<link rel="alternate" type="application/rss+xml" href="/feed.xml">`
			if s.icon == "touch" {
				links += `<link rel="icon" href="/favicon-32.png" sizes="32x32"><link rel="apple-touch-icon" href="/apple-touch-icon.png" sizes="180x180">`
			}
			fmt.Fprintf(w, `<html><head><title>%s</title>%s</head><body><h1>%s</h1></body></html>`, s.name, links, s.name)
		case r.URL.Path == "/feed.xml":
			fmt.Fprintf(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>%s</title><link>%s/</link>`, s.name, srv.URL)
			for i, p := range s.posts {
				pub := now.Add(-time.Duration(3+i*29+len(s.name)) * time.Hour).Format(time.RFC1123Z)
				fmt.Fprintf(w, `<item><title>%s</title><link>%s/posts/%d</link><guid>%s/posts/%d</guid><pubDate>%s</pubDate><description><![CDATA[%s]]></description></item>`,
					strings.ReplaceAll(p.title, "&", "&amp;"), srv.URL, i, srv.URL, i, pub, body(p))
			}
			fmt.Fprint(w, `</channel></rss>`)
		case r.URL.Path == "/apple-touch-icon.png" && s.icon == "touch":
			w.Write(encode(drawIcon(s.bg, s.shape, 180), func(b *bytes.Buffer, i image.Image) error { return png.Encode(b, i) }))
		case r.URL.Path == "/favicon-32.png" && s.icon == "touch":
			w.Write(encode(drawIcon(color.NRGBA{0xFF, 0, 0, 0xFF}, "", 32), func(b *bytes.Buffer, i image.Image) error { return png.Encode(b, i) }))
		case r.URL.Path == "/favicon.ico" && s.icon == "ico":
			w.Write(encode(drawIcon(s.bg, s.shape, 64), func(b *bytes.Buffer, i image.Image) error { return ico.Encode(b, i) }))
		case r.URL.Path == "/banner.png":
			w.Write(encode(banner(1600, 640, s.bg, color.NRGBA{0xF7, 0xC5, 0x9F, 0xFF}), func(b *bytes.Buffer, i image.Image) error { return png.Encode(b, i) }))
		case strings.HasPrefix(r.URL.Path, "/posts/"):
			var i int
			fmt.Sscanf(r.URL.Path, "/posts/%d", &i)
			p := s.posts[i]
			fmt.Fprintf(w, `<!doctype html><html><head><title>%s</title><script>trackEverything()</script><style>body{}</style></head>
<body><header><a href="/">%s</a> <nav><a href="/about">About</a> <a href="/archive">Archive</a></nav></header>
<div class="cookie-banner" style="display:none">We use cookies</div>
<article><h1>%s</h1><p><em>%s</em></p><img src="/banner.png" alt="Banner">
<p>%s</p><h2>How it works</h2><p>%s It builds on <a href="/posts/1">an earlier post</a> and a <strong>very</strong> simple idea.</p>
<blockquote><p>Measure first. Optimise second. Write it down always.</p></blockquote>
<ul><li>Start with the simplest version</li><li>Measure it honestly</li><li>Only then reach for <code>clever</code> tricks</li></ul>
<pre>for item := range parser.Items() {
    ui.Append(item)
}</pre><p>%s</p></article>
<aside>Related posts you might like</aside><footer>© %s</footer><script>more()</script></body></html>`,
				p.title, s.name, p.title, p.lede, filler[0], filler[1], filler[2], s.name)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestDemo builds the app against the fake web using the real discovery,
// icon and article code paths, and (with SHOTS_DIR set) saves screenshots.
func TestDemo(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(Theme{})
	now := time.Date(2026, 12, 17, 11, 0, 0, 0, time.UTC)
	tmp := t.TempDir()
	s, _ := store.Load(tmp)
	c := fetch.New(filepath.Join(tmp, "cache"))
	ctx := context.Background()
	baseline := now.Add(-5 * time.Hour)
	for _, si := range sites {
		srv := serve(t, si, now)
		f, items, err := c.Discover(ctx, srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		f.IconFile, _ = c.Icon(ctx, f.SiteURL)
		if (si.icon == "") != (f.IconFile == "") {
			t.Fatalf("%s: icon %q", si.name, f.IconFile)
		}
		if si.icon == "touch" && !strings.HasSuffix(f.IconFile, ".png") {
			t.Fatalf("expected touch icon png, got %q", f.IconFile)
		}
		f.Category = si.category
		f = s.Add(f, now.Add(-60*24*time.Hour))
		seen := now.Add(-2 * 24 * time.Hour)
		if si.fresh {
			seen = now.Add(-2 * time.Hour)
		}
		f.Merge(items, seen)
		for i := 0; i < si.opens; i++ {
			s.RecordOpen(&store.Item{Feed: f}, now.Add(-time.Duration(i+1)*24*time.Hour))
		}
	}
	s.Feeds[3].Items[0].Read = true // a read card for contrast

	// Rail order: categories A-Z, Uncategorised last, then by likelihood.
	var order []string
	for _, g := range s.Ordered(now) {
		for _, f := range g.Feeds {
			order = append(order, g.Category+"/"+f.Title)
		}
	}
	want := "Science/Orbital Notes Science/Bench & Beaker Tech/Quiet Pixels Tech/Systems Journal Writing/Slow Reading Club Uncategorised/Field & Fern"
	if got := strings.Join(order, " "); got != want {
		t.Fatalf("rail order\n got %s\nwant %s", got, want)
	}

	w := test.NewTempWindow(t, widget.NewLabel(""))
	w.SetPadded(false)
	w.Canvas().(interface{ SetScale(float32) }).SetScale(2)
	u := New(w, s, c)
	u.Now = func() time.Time { return now }
	u.Baseline = baseline
	u.Reload()
	w.SetContent(u.Content())
	w.Resize(fyne.NewSize(1280, 820))

	for _, it := range u.grid.items {
		if n := len(strings.Fields(it.Excerpt)); n != fetch.ExcerptWords || !strings.HasSuffix(it.Excerpt, "…") {
			t.Fatalf("excerpt has %d words", n)
		}
	}
	shot(t, w, "1-rail-and-cards")

	it := s.Feeds[0].Items[0]
	art := u.reader.Load(ctx, it)
	// Stream with a direct applier so the images load synchronously for the shot.
	u.reader.Stream(ctx, art, func(f func()) { f() })
	txt := ""
	for _, b := range art.Blocks {
		if rt, ok := b.(*widget.RichText); ok {
			for _, sg := range rt.Segments {
				txt += sg.Textual() + "\n"
			}
		}
	}
	if strings.Contains(txt, "trackEverything") || strings.Contains(txt, "Archive") || strings.Contains(txt, "cookies") || !strings.Contains(txt, "How it works") {
		t.Fatalf("reader content wrong:\n%s", txt)
	}
	u.ShowReader(it, container.NewVBox(art.Blocks...))
	shot(t, w, "2-reader")

	u.SelectFeed(s.Feeds[2])
	shot(t, w, "3-one-feed-selected")

	u.SelectFeed(nil)
	u.ShowAddDialog()
	shot(t, w, "4-add-feed-dialog")

	// Dark variant (the app follows the OS setting).
	a.Settings().SetTheme(darkOnly{})
	w2 := test.NewTempWindow(t, widget.NewLabel(""))
	w2.SetPadded(false)
	w2.Canvas().(interface{ SetScale(float32) }).SetScale(2)
	u2 := New(w2, s, c)
	u2.Now = func() time.Time { return now }
	u2.Baseline = baseline
	u2.Reload()
	w2.SetContent(u2.Content())
	w2.Resize(fyne.NewSize(1280, 820))
	shot(t, w2, "5-dark-mode")
}

type darkOnly struct{ Theme }

func (d darkOnly) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return d.Theme.Color(n, theme.VariantDark)
}

func shot(t *testing.T, w fyne.Window, name string) {
	dir := os.Getenv("SHOTS_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
