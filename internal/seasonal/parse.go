// Package seasonal turns the wiki's Seasonal page into seasonal graphics.
package seasonal

import (
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Item is one image in a gallery of the Seasonal page, in page order.
type Item struct {
	Category string // h1: Spring, Summer, Autumn, Winter, Others
	Event    string // the nearest h2 or h3, e.g. "Swimsuit Mode"
	File     string // wiki file name with spaces, e.g. "Nevada Kai Full Summer 2024.png"
	Caption  string // gallery caption, whitespace collapsed
	Link     string // page the caption links to, e.g. "Seasonal/Summer_2024"
	Source   string // "" (English wiki) or "manual" (local file, from the overrides)
}

// ParseItems reads gallery images from the rendered HTML of the Seasonal page.
// Images before the first h1 that is a season category are ignored.
func ParseItems(doc string) ([]Item, error) {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	p := parser{}
	p.walk(root)
	return p.items, nil
}

type parser struct {
	category, h2, h3 string
	items            []Item
}

func (p *parser) walk(n *html.Node) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "h1":
			p.category = cleanText(textOf(n))
			p.h2, p.h3 = "", ""
			return
		case "h2":
			p.h2, p.h3 = cleanText(textOf(n)), ""
			return
		case "h3":
			p.h3 = cleanText(textOf(n))
			return
		case "li":
			if hasClass(n, "gallerybox") {
				p.addItem(n)
				return
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		p.walk(c)
	}
}

func (p *parser) addItem(box *html.Node) {
	if !isCategory(p.category) || p.h2 == "" {
		return
	}
	item := Item{Category: p.category, Event: p.h2}
	if p.h3 != "" {
		item.Event = p.h3
	}
	find(box, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return false
		}
		if n.Data == "a" && item.File == "" {
			if f, ok := strings.CutPrefix(attr(n, "href"), "/File:"); ok {
				item.File = fileTitle(f)
			}
		}
		if n.Data == "div" && hasClass(n, "gallerytext") {
			item.Caption = cleanText(textOf(n))
			find(n, func(a *html.Node) bool {
				if a.Type == html.ElementNode && a.Data == "a" {
					item.Link = pageTitle(attr(a, "href"))
					return true
				}
				return false
			})
		}
		return false
	})
	if item.File != "" {
		p.items = append(p.items, item)
	}
}

func isCategory(s string) bool {
	switch s {
	case "Spring", "Summer", "Autumn", "Winter", "Others":
		return true
	}
	return false
}

// fileTitle decodes "Haruna_Mitsukoshi.png" or "%E2%80%A6" to a title with spaces.
func fileTitle(s string) string {
	if u, err := url.PathUnescape(s); err == nil {
		s = u
	}
	return strings.ReplaceAll(s, "_", " ")
}

// pageTitle turns a wiki link into a page title without the fragment:
// "/Seasonal/Summer_2024#x" -> "Seasonal/Summer_2024", and a red link
// "/w/index.php?title=Seasonal/Early_Summer_2025&action=edit&redlink=1"
// -> "Seasonal/Early_Summer_2025".
func pageTitle(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	if t := u.Query().Get("title"); t != "" {
		return t
	}
	return strings.TrimPrefix(u.Path, "/")
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		// Skip the "[edit]" links next to headings.
		if n.Type == html.ElementNode && n.Data == "span" && hasClass(n, "mw-editsection") {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// cleanText collapses whitespace and removes invisible marks the wiki
// sometimes leaves in headings (U+200E LEFT-TO-RIGHT MARK).
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\u200e", "")
	return strings.Join(strings.Fields(s), " ")
}

// find visits n's descendants depth-first; when fn returns true the
// children of that node are not visited and the search stops.
func find(n *html.Node, fn func(*html.Node) bool) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if fn(c) || find(c, fn) {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasClass(n *html.Node, class string) bool {
	for _, c := range strings.Fields(attr(n, "class")) {
		if c == class {
			return true
		}
	}
	return false
}
