package fetch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGetSendsBrowserHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		_, _ = w.Write([]byte("<html><body>ok</body></html>"))
	}))
	defer srv.Close()

	c := New(t.TempDir())
	if _, _, err := c.Page(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}
	ua := got.Get("User-Agent")
	if !strings.HasPrefix(ua, "Mozilla/5.0") || strings.Contains(strings.ToLower(ua), "stillwater") {
		t.Errorf("User-Agent should look like a browser, got %q", ua)
	}
	if !strings.Contains(got.Get("Accept"), "text/html") {
		t.Errorf("Accept header = %q, want it to include text/html", got.Get("Accept"))
	}
	if got.Get("Accept-Language") == "" {
		t.Error("Accept-Language header should be set")
	}
}

func TestFetchCondConditionalGET(t *testing.T) {
	const atom = `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom">
<title>T</title><entry><title>Post</title><id>1</id>
<link href="https://x.example/1"/></entry></feed>`
	var reqETag, reqIMS string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqETag, reqIMS = r.Header.Get("If-None-Match"), r.Header.Get("If-Modified-Since")
		if reqETag == `"v1"` { // the client is revalidating with our validator
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Last-Modified", "Wed, 17 Dec 2026 00:00:00 GMT")
		_, _ = w.Write([]byte(atom))
	}))
	defer srv.Close()

	c := New(t.TempDir())
	items, etag, lastMod, notMod, err := c.FetchCond(context.Background(), srv.URL, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if notMod || len(items) != 1 {
		t.Fatalf("first fetch: notModified=%v items=%d, want false/1", notMod, len(items))
	}
	if etag != `"v1"` || lastMod == "" {
		t.Fatalf("first fetch should return validators, got etag=%q lastMod=%q", etag, lastMod)
	}

	// Second fetch replays the validators and must get a 304 with no items.
	items2, etag2, _, notMod2, err := c.FetchCond(context.Background(), srv.URL, etag, lastMod)
	if err != nil {
		t.Fatal(err)
	}
	if !notMod2 || len(items2) != 0 {
		t.Fatalf("revalidation: notModified=%v items=%d, want true/0", notMod2, len(items2))
	}
	if etag2 != `"v1"` {
		t.Errorf("304 should echo the validator back, got %q", etag2)
	}
	if reqETag != `"v1"` || reqIMS == "" {
		t.Errorf("client should send If-None-Match/If-Modified-Since, got %q / %q", reqETag, reqIMS)
	}
}

func TestIconCandidatesPreferAppleTouchIcon(t *testing.T) {
	page := []byte(`<html><head>
<link rel="icon" href="/favicon-32.png" sizes="32x32">
<link rel="icon" href="/favicon-192.png" sizes="192x192">
<link rel="apple-touch-icon" href="/touch-120.png" sizes="120x120">
<link rel="apple-touch-icon" href="/touch-180.png" sizes="180x180">
</head><body></body></html>`)
	base, _ := url.Parse("https://site.example/blog/")
	got := IconCandidates(page, base)
	want := []string{"/touch-180.png", "/touch-120.png", "/favicon-192.png", "/favicon-32.png", "/apple-touch-icon.png", "/apple-touch-icon-precomposed.png", "/favicon.ico"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if !strings.HasSuffix(got[i], want[i]) {
			t.Fatalf("pos %d: got %v", i, got)
		}
	}
}

func TestDiscoverFromSiteAndIcon(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Write([]byte(`<html><head><link rel="alternate" type="application/rss+xml" href="/posts.rss">
<link rel="apple-touch-icon" href="/touch.png"></head><body>hi</body></html>`))
		case "/posts.rss":
			w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>Site</title><link>` + srv.URL + `/</link>
<item><title>One</title><link>` + srv.URL + `/1</link><guid>1</guid><description>&lt;p&gt;Body text&lt;/p&gt;</description></item></channel></rss>`))
		case "/touch.png":
			w.Write(tinyPNG())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New(t.TempDir())
	f, items, err := c.Discover(context.Background(), srv.URL)
	if err != nil || f.URL != srv.URL+"/posts.rss" || f.Title != "Site" || len(items) != 1 || items[0].Excerpt != "Body text" {
		t.Fatalf("discover: %v %+v %+v", err, f, items)
	}
	p, err := c.Icon(context.Background(), f.SiteURL)
	if err != nil || !strings.HasSuffix(p, ".png") {
		t.Fatalf("icon: %v %q", err, p)
	}
}
