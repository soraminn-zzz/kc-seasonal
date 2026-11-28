// Package wikiwiki reads the Japanese KanColle wiki (wikiwiki.jp/kancolle)
// page that lists limited-time ("seasonal") graphics. Only the text is used
// (section, year, ship name with remodel stage, mode name); images from
// that wiki are never used, as the wiki asks.
package wikiwiki

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// LimitedURL is the page "艦娘カード一覧(期間限定グラフィック)".
const LimitedURL = "https://wikiwiki.jp/kancolle/%E8%89%A6%E5%A8%98%E3%82%AB%E3%83%BC%E3%83%89%E4%B8%80%E8%A6%A7(%E6%9C%9F%E9%96%93%E9%99%90%E5%AE%9A%E3%82%B0%E3%83%A9%E3%83%95%E3%82%A3%E3%83%83%E3%82%AF)"

// Entry is one graphic listed on the page, in page order.
type Entry struct {
	Group   string // h2, e.g. "期間限定グラフィック", "イベント・コラボ限定グラフィック"
	Section string // h3 without the "限定グラフィック" suffix, e.g. "夏季"
	Year    int    // 0 when the table has no year (some collaborations)
	Name    string // ship name with remodel stage, e.g. "潮改二"
	Mode    string // e.g. "水着mode"
	Order   int
}

// Fetch downloads the page.
func Fetch(ctx context.Context, userAgent string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, LimitedURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", fmt.Errorf("wikiwiki request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wikiwiki request: status %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("wikiwiki response: %w", err)
	}
	return string(body), nil
}

var (
	reNote   = regexp.MustCompile(`\*\d+`)
	reDigits = regexp.MustCompile(`[0-9]`)
)

// Parse reads the entries under the h2 sections that list graphics.
func Parse(doc string) ([]Entry, error) {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	p := parser{}
	p.walk(root)
	if len(p.entries) == 0 {
		return nil, fmt.Errorf("no entries found; the page layout may have changed")
	}
	return p.entries, nil
}

type parser struct {
	group, section string
	year           int
	entries        []Entry
}

func (p *parser) walk(n *html.Node) {
	if n.Type == html.ElementNode {
		switch n.Data {
		case "h2":
			p.group, p.section = clean(text(n)), ""
			return
		case "h3":
			p.section = sectionName(text(n))
			return
		case "table":
			p.year = 0
		case "th":
			if p.listing() {
				// "2<br>0<br>1<br>6<br>年（三周年）": the first four digits are the year.
				digits := strings.Join(reDigits.FindAllString(text(n), -1), "")
				if len(digits) >= 4 && strings.HasPrefix(digits, "20") {
					p.year, _ = strconv.Atoi(digits[:4])
				}
			}
			return
		case "td":
			if p.listing() {
				p.addEntry(clean(text(n)))
			}
			return
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		p.walk(c)
	}
}

// listing tells whether the parser is inside a section that lists graphics
// (not the summary table at the top of the page).
func (p *parser) listing() bool {
	return p.section != "" && strings.HasSuffix(p.group, "限定グラフィック")
}

func (p *parser) addEntry(s string) {
	s = strings.TrimSpace(reNote.ReplaceAllString(s, ""))
	name, mode, ok := splitNameMode(s)
	if !ok {
		return // empty cells, notes and the summary rows ("長門(2)、多摩(2)、…")
	}
	p.entries = append(p.entries, Entry{
		Group:   p.group,
		Section: p.section,
		Year:    p.year,
		Name:    name,
		Mode:    mode,
		Order:   len(p.entries) + 1,
	})
}

// splitNameMode splits "艦名(…mode)" into the ship name and the mode. The
// name may have its own parentheses and the mode may have nested ones or a
// note after it:
//
//	宗谷(灯台補給船)(Xmasmode)            -> 宗谷(灯台補給船), Xmasmode
//	大潮 (F作業(釣りアゲ)mode)            -> 大潮, F作業(釣りアゲ)mode
//	浜波 (私服お出かけmode) (バレンタイン仕様) -> 浜波, 私服お出かけmode(バレンタイン仕様)
//
// The mode starts at the first top-level parentheses that contain "mode";
// text without such parentheses is not an entry.
func splitNameMode(s string) (name, mode string, ok bool) {
	type group struct{ start, end int } // byte offsets of "(" and after ")"
	var groups []group
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(', '（':
			if depth == 0 {
				start = i
			}
			depth++
		case ')', '）':
			if depth == 0 {
				return "", "", false
			}
			depth--
			if depth == 0 {
				groups = append(groups, group{start, i + len(string(r))})
			}
		}
	}
	if depth != 0 {
		return "", "", false
	}
	for gi, g := range groups {
		_, open := utf8.DecodeRuneInString(s[g.start:])
		_, closing := utf8.DecodeLastRuneInString(s[:g.end])
		inner := s[g.start+open : g.end-closing]
		if !strings.Contains(strings.ToLower(inner), "mode") {
			continue
		}
		if strings.TrimSpace(s[g.end:]) != "" && !onlyGroups(s[g.end:]) {
			return "", "", false
		}
		mode = strings.TrimSpace(inner)
		for _, rest := range groups[gi+1:] {
			mode += strings.TrimSpace(s[rest.start:rest.end])
		}
		name = strings.TrimSpace(s[:g.start])
		if name == "" {
			return "", "", false
		}
		return name, mode, true
	}
	return "", "", false
}

// onlyGroups tells whether s is only parenthesized groups and spaces.
func onlyGroups(s string) bool {
	depth := 0
	for _, r := range s {
		switch {
		case r == '(' || r == '（':
			depth++
		case r == ')' || r == '）':
			depth--
		case depth == 0 && r != ' ' && r != '\u3000':
			return false
		}
	}
	return depth == 0
}

// sectionName turns "桃の節句・WhiteDay*2限定グラフィック" into "桃の節句・WhiteDay".
func sectionName(s string) string {
	s = reNote.ReplaceAllString(clean(s), "")
	s = strings.TrimSuffix(s, "グラフィック")
	s = strings.TrimSuffix(s, "限定")
	return strings.TrimSpace(s)
}

func text(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

func clean(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
