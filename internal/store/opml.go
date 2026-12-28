package store

import (
	"encoding/xml"
	"strings"
)

// OPML is the de-facto interchange format for feed subscriptions, supported by
// most readers. Stillwater exports and imports it so people can move their
// subscriptions in and out. Categories map to nesting: feeds in a category sit
// under an outline named for that category; Uncategorised feeds sit at the top.

type opmlDoc struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    opmlHead `xml:"head"`
	Body    opmlBody `xml:"body"`
}

type opmlHead struct {
	Title string `xml:"title,omitempty"`
}

type opmlBody struct {
	Outlines []opmlOutline `xml:"outline"`
}

type opmlOutline struct {
	Text     string        `xml:"text,attr"`
	Title    string        `xml:"title,attr,omitempty"`
	Type     string        `xml:"type,attr,omitempty"`
	XMLURL   string        `xml:"xmlUrl,attr,omitempty"`
	HTMLURL  string        `xml:"htmlUrl,attr,omitempty"`
	Category string        `xml:"category,attr,omitempty"`
	Children []opmlOutline `xml:"outline"`
}

// ExportOPML renders subscriptions as OPML 2.0. Pass Store.Subscriptions(),
// which is already sorted (category A–Z, Uncategorised last, then title).
func ExportOPML(subs Subscriptions) ([]byte, error) {
	doc := opmlDoc{Version: "2.0", Head: opmlHead{Title: "Stillwater subscriptions"}}
	var groups []*opmlOutline
	idx := map[string]*opmlOutline{}
	var uncategorised []opmlOutline
	for _, fe := range subs.Feeds {
		o := opmlOutline{Text: fe.Title, Title: fe.Title, Type: "rss", XMLURL: fe.URL, HTMLURL: fe.SiteURL}
		cn := CategoryName(fe.Category)
		if cn == Uncategorised {
			uncategorised = append(uncategorised, o)
			continue
		}
		g := idx[cn]
		if g == nil {
			groups = append(groups, &opmlOutline{Text: cn, Title: cn})
			g = groups[len(groups)-1]
			idx[cn] = g
		}
		g.Children = append(g.Children, o)
	}
	for _, g := range groups {
		doc.Body.Outlines = append(doc.Body.Outlines, *g)
	}
	doc.Body.Outlines = append(doc.Body.Outlines, uncategorised...)

	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	out := append([]byte(xml.Header), b...)
	return append(out, '\n'), nil
}

// ParseOPML reads an OPML document into a Subscriptions list. A feed's category
// comes from its own category attribute, else from the outline it is nested in.
// The result is meant for ImportSubscriptions (which adds, never overwrites).
func ParseOPML(data []byte) (Subscriptions, error) {
	var doc opmlDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return Subscriptions{}, err
	}
	subs := Subscriptions{Version: subscriptionsVersion}
	var walk func(outlines []opmlOutline, category string)
	walk = func(outlines []opmlOutline, category string) {
		for _, o := range outlines {
			if url := strings.TrimSpace(o.XMLURL); url != "" {
				title := strings.TrimSpace(o.Title)
				if title == "" {
					title = strings.TrimSpace(o.Text)
				}
				cat := strings.TrimSpace(o.Category)
				if cat == "" {
					cat = category
				}
				subs.Feeds = append(subs.Feeds, FeedExport{
					URL: url, SiteURL: strings.TrimSpace(o.HTMLURL), Title: title, Category: cat,
				})
			}
			if len(o.Children) > 0 {
				// A container outline names the category for the feeds it holds.
				cat := strings.TrimSpace(o.Text)
				if cat == "" {
					cat = strings.TrimSpace(o.Title)
				}
				if cat == "" {
					cat = category
				}
				walk(o.Children, cat)
			}
		}
	}
	walk(doc.Body.Outlines, "")
	return subs, nil
}
