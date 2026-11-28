package seasonal

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"kc-seasonal/internal/wikiwiki"
)

// ShipRef is what Classify needs to know about a ship.
type ShipRef struct {
	ID          int
	SortNo      int
	NameEn      string
	NameJa      string
	RemodelFrom string // NameEn of the remodel source, "" for none
}

// Section is a group of seasonal graphics as the Japanese wiki sorts them,
// e.g. "夏季" or "なか卯コラボ".
type Section struct {
	NameJa   string
	Group    string // "期間限定グラフィック" or "イベント・コラボ限定グラフィック"
	Category string // spring, summer, autumn, winter, other
	Order    int
}

// ClassifyStats reports how the matching went.
type ClassifyStats struct {
	Matched       int              // graphics matched to an entry of the Japanese wiki
	StageChanged  []string         // "file: old ship -> new ship"
	YearChanged   []string         // "file: old year -> new year" (matched with a one-year difference)
	Unmatched     int              // graphics placed by the section map only
	UnknownNames  []string         // names on the Japanese wiki that are not ships
	EntriesUnused []wikiwiki.Entry // entries with no graphic (no image on the English wiki)
}

// Classify puts every graphic into a section of the Japanese wiki
// (wikiwiki.jp/kancolle "艦娘カード一覧(期間限定グラフィック)") and takes the
// mode name from it. Its remodel stage replaces the one read from an
// English wiki caption (captions often omit "Kai").
//
// A graphic matches an entry when they are the same ship line (same first
// remodel stage), the same year (or the entry has no year) and the entry's
// section is allowed for one of the graphic's English wiki events
// (Overrides.SectionMap). Exact remodel stage matches are taken first.
// Graphics without a match go to the first allowed section.
func Classify(graphics []Graphic, entries []wikiwiki.Entry, ships []ShipRef, ov Overrides) ([]Section, ClassifyStats, error) {
	var st ClassifyStats
	byEn := map[string]ShipRef{}
	byJa := map[string]string{}    // normalized Japanese name -> NameEn
	ambiguous := map[string]bool{} // Japanese names shared by several ships (e.g. 宗谷)
	for _, s := range ships {
		byEn[s.NameEn] = s
		k := normJa(s.NameJa)
		if _, dup := byJa[k]; dup {
			ambiguous[k] = true
			continue
		}
		byJa[k] = s.NameEn
	}
	for ja, en := range ov.JaNameAliases {
		if _, ok := byEn[en]; !ok {
			return nil, st, fmt.Errorf("ja_name_aliases: unknown ship %q for %q", en, ja)
		}
		byJa[normJa(ja)] = en
	}
	rootOf := func(en string) string {
		seen := map[string]bool{}
		for {
			s, ok := byEn[en]
			if !ok || s.RemodelFrom == "" || seen[en] {
				return en
			}
			seen[en] = true
			en = s.RemodelFrom
		}
	}

	// Sections in page order, plus the ones only the section map names.
	sections := map[string]*Section{}
	addSection := func(name, group string) {
		if _, ok := sections[name]; !ok {
			sections[name] = &Section{NameJa: name, Group: group, Category: ov.SectionCategories[name], Order: len(sections) + 1}
		}
	}
	type entry struct {
		wikiwiki.Entry
		ship, root string
		ambiguous  bool // the name does not tell the remodel stage
		used       bool
	}
	var list []*entry
	for _, e := range entries {
		addSection(e.Section, e.Group)
		en, ok := byJa[normJa(e.Name)]
		if !ok {
			st.UnknownNames = append(st.UnknownNames, e.Name)
			continue
		}
		list = append(list, &entry{Entry: e, ship: en, root: rootOf(en), ambiguous: ambiguous[normJa(e.Name)]})
	}

	allowed := func(g *Graphic) ([]string, error) {
		if fo := ov.Files[g.FileNormal]; len(fo.Sections) > 0 {
			return fo.Sections, nil
		}
		var out []string
		for _, ev := range g.Events {
			secs, ok := ov.SectionMap[ev]
			if !ok || len(secs) == 0 {
				return nil, fmt.Errorf("section_map has no section for event %q", ev)
			}
			out = append(out, secs...)
		}
		return out, nil
	}
	contains := func(list []string, s string) bool {
		for _, x := range list {
			if x == s {
				return true
			}
		}
		return false
	}

	matched := make([]bool, len(graphics))
	// Pass 1: same remodel stage. Pass 2: same ship line, other stage.
	// Pass 3: same remodel stage, year off by one (events around New Year,
	// e.g. Winter Comiket, are dated differently by the two wikis).
	for pass := 1; pass <= 3; pass++ {
		for i := range graphics {
			g := &graphics[i]
			if matched[i] || g.Kind != "ship" {
				continue
			}
			secs, err := allowed(g)
			if err != nil {
				return nil, st, err
			}
			root := rootOf(g.Ship)
			for _, e := range list {
				if e.used || e.root != root || !contains(secs, e.Section) {
					continue
				}
				yearOK := e.Year == 0 || e.Year == g.Year
				if pass == 3 {
					yearOK = e.Year == g.Year-1 || e.Year == g.Year+1
				}
				sameStage := e.ship == g.Ship || e.ambiguous
				if !yearOK || (pass != 2 && !sameStage) {
					continue
				}
				e.used, matched[i] = true, true
				g.Section, g.Mode, g.ModeBy = e.Section, e.Mode, "wikiwiki"
				if m := ov.Files[g.FileNormal].Mode; m != "" {
					g.Mode, g.ModeBy = m, "override" // checked by viewing the image
				}
				// Year-end events are dated differently by the two wikis;
				// the Japanese wiki's year is used (e.g. Winter Comiket 2017).
				if pass == 3 && ov.Files[g.FileNormal].Year == 0 {
					st.YearChanged = append(st.YearChanged, fmt.Sprintf("%s: %d -> %d", g.FileNormal, g.Year, e.Year))
					g.Year = e.Year
				}
				// The Japanese wiki's remodel stage replaces one read from a
				// caption, unless the file name backs the caption up.
				// A stage from a "<ship> Full ..." or "<ID> Ship ..." file
				// name or from the overrides is kept.
				if !sameStage && g.ShipBy == "caption" && !fileBacksStage(g.FileNormal, byEn[g.Ship], byEn[e.ship]) {
					st.StageChanged = append(st.StageChanged, fmt.Sprintf("%s: %s -> %s", g.FileNormal, g.Ship, e.ship))
					g.Ship, g.ShipBy = e.ship, "wikiwiki"
				}
				st.Matched++
				break
			}
		}
	}
	// Mode names seen per section, year and English wiki event among the
	// matched graphics, to name the others.
	type key struct {
		section string
		year    int
		event   string
	}
	seen := map[key]map[string]int{}
	for i := range graphics {
		g := &graphics[i]
		if !matched[i] {
			continue
		}
		for _, ev := range g.Events {
			k := key{g.Section, g.Year, ev}
			if seen[k] == nil {
				seen[k] = map[string]int{}
			}
			seen[k][g.Mode]++
		}
	}
	for i := range graphics {
		g := &graphics[i]
		if matched[i] {
			continue
		}
		secs, err := allowed(g)
		if err != nil {
			return nil, st, err
		}
		g.Section = secs[0]
		g.Mode, g.ModeBy = modeFor(g, ov, func(ev string) map[string]int { return seen[key{g.Section, g.Year, ev}] })
		st.Unmatched++
	}
	for _, e := range list {
		if !e.used {
			st.EntriesUnused = append(st.EntriesUnused, e.Entry)
		}
	}

	var out []Section
	for i := range graphics {
		addSection(graphics[i].Section, "")
	}
	for _, s := range sections {
		if s.Category == "" {
			return nil, st, fmt.Errorf("section_categories has no category for %q", s.NameJa)
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out, st, nil
}

// modeFor names the mode of a graphic that no Japanese wiki entry matched:
// the overrides, then a word in the file name, then the most common mode of
// the same section, year and event, then the event's default.
func modeFor(g *Graphic, ov Overrides, sameEvent func(event string) map[string]int) (string, string) {
	if m := ov.Files[g.FileNormal].Mode; m != "" {
		return m, "override"
	}
	words := make([]string, 0, len(ov.ModeKeywords))
	for w := range ov.ModeKeywords {
		words = append(words, w)
	}
	sort.Strings(words)
	for _, w := range words {
		if strings.Contains(strings.ToLower(g.FileNormal), strings.ToLower(w)) {
			return ov.ModeKeywords[w], "keyword"
		}
	}
	counts := map[string]int{}
	for _, ev := range g.Events {
		for m, n := range sameEvent(ev) {
			counts[m] += n
		}
	}
	best, bestN := "", 0
	for m, n := range counts {
		if n > bestN || (n == bestN && m < best) {
			best, bestN = m, n
		}
	}
	if best != "" {
		return best, "same-event"
	}
	for _, ev := range g.Events {
		if m := ov.ModeByEvent[ev]; m != "" {
			return m, "event"
		}
	}
	return "", ""
}

var reLeadingNumber = regexp.MustCompile(`(?i)^(?:kanmusu)?\s*(\d+)`)

// fileBacksStage tells whether the file name supports the remodel stage cur
// rather than other: it spells cur's name with its stage ("Isuzu Kai Ni
// Summer.png"), or its leading number is cur's ship ID or card number and
// not other's ("KanMusu262Christmas.png" for Zuikaku Kai Ni, card 262).
func fileBacksStage(file string, cur, other ShipRef) bool {
	squash := func(s string) string {
		return strings.ToLower(strings.NewReplacer(" ", "", "_", "").Replace(s))
	}
	if cur.RemodelFrom != "" && strings.Contains(squash(file), squash(cur.NameEn)) {
		return true
	}
	if m := reLeadingNumber.FindStringSubmatch(file); m != nil {
		n, _ := strconv.Atoi(m[1])
		is := func(s ShipRef) bool { return n == s.ID || n == s.SortNo }
		return is(cur) && !is(other)
	}
	return false
}

// normJa makes small spelling differences equal: spaces and "・"
// ("瑞鳳改二・乙" and "瑞鳳改二乙").
func normJa(s string) string {
	s = strings.ReplaceAll(s, "・", "")
	return strings.Join(strings.Fields(s), "")
}
