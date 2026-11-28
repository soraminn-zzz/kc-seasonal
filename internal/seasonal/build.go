package seasonal

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Overrides are hand-written corrections for what the rules cannot decide.
// They live in data/overrides.json.
type Overrides struct {
	// Files maps a wiki file name (normal or damaged) to a fixed ship and/or year.
	Files map[string]FileOverride `json:"files"`
	// PageYears maps a season page (e.g. "Seasonal/Nakau_Collaboration") to its year.
	PageYears map[string]int `json:"page_years"`
	// MissingNormals maps a damaged image whose normal image is not listed on
	// the page to that normal image's file name (it exists on the wiki).
	MissingNormals map[string]string `json:"missing_normals"`
	// SkipFiles lists files to leave out, with the reason.
	SkipFiles map[string]string `json:"skip_files"`
	// SectionMap maps an English wiki event to the Japanese wiki sections it
	// may belong to; the first one is used when no entry matches.
	SectionMap map[string][]string `json:"section_map"`
	// SectionCategories maps a Japanese wiki section to spring, summer,
	// autumn, winter or other.
	SectionCategories map[string]string `json:"section_categories"`
	// JaNameAliases maps a ship name written on the Japanese wiki to the
	// English wiki ship name when the Japanese names differ.
	JaNameAliases map[string]string `json:"ja_name_aliases"`
	// ModeKeywords maps a word in a file name to a mode name, for graphics
	// that no Japanese wiki entry matches (e.g. "Surigao").
	ModeKeywords map[string]string `json:"mode_keywords"`
	// ModeByEvent is the mode name for an English wiki event when nothing
	// else gives one (e.g. "Saury Festival": "秋刀魚mode").
	ModeByEvent map[string]string `json:"mode_by_event"`
	// Pairs maps a damaged image to its normal image when the names and the
	// order on the page do not tell.
	Pairs map[string]string `json:"pairs"`
	// ExtraItems are English wiki images that are not listed on the
	// Seasonal page but match an entry of the Japanese wiki.
	ExtraItems []ExtraItem `json:"extra_items"`
}

// ExtraItem adds a normal image (and its damaged image) as if it were
// listed on the Seasonal page under Event.
type ExtraItem struct {
	Category string `json:"category"` // Spring, Summer, Autumn, Winter, Others
	Event    string `json:"event"`
	File     string `json:"file"`
	Damaged  string `json:"damaged,omitempty"`
	Caption  string `json:"caption"`
	// Source is "" for an English wiki file, or "manual" for a local file
	// in data/manual-images/; File and Damaged are then "manual/<file name>".
	Source string `json:"source,omitempty"`
	Origin string `json:"origin,omitempty"` // where a manual file came from
	Reason string `json:"reason"`
}

// WithExtras returns items followed by the extra items of the overrides.
func WithExtras(items []Item, ov Overrides) []Item {
	out := append([]Item(nil), items...)
	for _, x := range ov.ExtraItems {
		out = append(out, Item{Category: x.Category, Event: x.Event, File: x.File, Caption: x.Caption, Source: x.Source})
		if x.Damaged != "" {
			out = append(out, Item{Category: x.Category, Event: x.Event, File: x.Damaged, Caption: x.Caption + " Damaged", Source: x.Source})
		}
	}
	return out
}

// FileOverride fixes the ship (wiki ship name), the year and/or the
// Japanese wiki sections of one normal image file.
type FileOverride struct {
	Ship     string   `json:"ship,omitempty"`
	Year     int      `json:"year,omitempty"`
	Sections []string `json:"sections,omitempty"` // replaces the sections allowed by section_map
	Mode     string   `json:"mode,omitempty"`     // mode name when no Japanese wiki entry matches
	Reason   string   `json:"reason"`
}

// Event is a seasonal event as listed on the English wiki.
type Event struct {
	NameEn   string
	Category string // spring, summer, autumn, winter, other
	Order    int    // order of first appearance on the page
}

// Graphic is one seasonal graphic: a normal image and, if any, its damaged image.
type Graphic struct {
	Kind         string // "ship" or "npc"
	Ship         string // wiki ship name, for kind "ship"
	NPC          string // NPC name, for kind "npc"
	Year         int
	FileNormal   string
	FileDamaged  string
	Caption      string
	SeasonPage   string
	Events       []string // English wiki event names (Event.NameEn)
	ShipBy       string   // how the ship was decided: "file", "id", "caption", "override", "wikiwiki"
	Source       string   // "enwiki" or "manual"
	Section      string   // Japanese wiki section, set by Classify
	Costume      string   // costume group of the mode (data/costumes.json)
	CostumeOrder int
	Mode         string // mode name, e.g. "水着mode"
	ModeBy       string // where the mode name came from: "wikiwiki", "override", "keyword", "same-event", "event", ""
}

// Result is the outcome of Build.
type Result struct {
	Events   []Event
	Graphics []Graphic
	Skipped  []string // files left out on purpose (special attack cut-ins, skip_files)
	Problems []string // anything that could not be decided; import must stop
}

var (
	reFullFile  = regexp.MustCompile(`^(.+?) Full `)
	reShipID    = regexp.MustCompile(`^(\d+) Ship `)
	reDamaged   = regexp.MustCompile(`(?i)dam[ae]ged|dmg`) // "Dameged" is a typo on the wiki
	reCapDamage = regexp.MustCompile(`\bDamaged\b`)
	reNPCInName = regexp.MustCompile(`^([A-Za-z]+) NPC `)
	reYear      = regexp.MustCompile(`(?:^|[^0-9])(201[3-9]|20[2-9][0-9])(?:[^0-9]|$)`)
	reNPC       = regexp.MustCompile(`^NPC Ship [A-Za-z]+ ([A-Za-z]+) `)
	reAnniv     = regexp.MustCompile(`(?i)(first|second|third|fourth|fifth|sixth|seventh|eighth|ninth|tenth|eleventh|twelfth|thirteenth|fourteenth|fifteenth)_anniversary`)
	reAnnivNum  = regexp.MustCompile(`(?i)(\d{1,2})(?:st|nd|rd|th)[ _]anniversary`)
	ordinals    = []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth", "thirteenth", "fourteenth", "fifteenth"}
	categoryMap = map[string]string{"Spring": "spring", "Summer": "summer", "Autumn": "autumn", "Winter": "winter", "Others": "other"}
)

// Build pairs damaged images with their normal images and decides each
// graphic's ship (or NPC) and year. shipNames holds every wiki ship name
// (ships.name_en). The same normal file listed under several events
// becomes one graphic with several events.
func Build(items []Item, ships []ShipRef, ov Overrides) Result {
	var res Result
	idx := newShipIndex(ships)

	events := map[string]*Event{}
	byNormal := map[string]*Graphic{}
	var order []string
	var damaged []int                        // indexes of damaged items, paired after all normal images are known
	prevNormal := make([]string, len(items)) // normal file listed just before each item in the same event

	// Pass 1: events and normal images.
	lastNormal, lastEvent := "", ""
	for i, it := range items {
		if strings.Contains(it.File, "Special Attack") || ov.SkipFiles[it.File] != "" {
			res.Skipped = append(res.Skipped, it.File)
			continue
		}
		if _, ok := events[it.Event]; !ok {
			events[it.Event] = &Event{
				NameEn:   it.Event,
				Category: categoryMap[it.Category],
				Order:    len(events) + 1,
			}
		}
		if it.Event != lastEvent {
			lastNormal, lastEvent = "", it.Event
		}
		prevNormal[i] = lastNormal
		if isDamaged(it) {
			damaged = append(damaged, i)
			continue
		}
		lastNormal = it.File
		if g, ok := byNormal[it.File]; ok { // listed again under another event
			g.Events = appendUnique(g.Events, it.Event)
			continue
		}
		g := &Graphic{FileNormal: it.File, Caption: it.Caption, SeasonPage: it.Link, Events: []string{it.Event}, Source: sourceOf(it)}
		if err := decide(g, it, idx, ov); err != nil {
			res.Problems = append(res.Problems, err.Error())
			continue
		}
		byNormal[it.File] = g
		order = append(order, it.File)
	}

	// Pass 2: pair each damaged image with its normal image.
	normalKeys := map[string]string{} // pairKey -> normal file
	for _, f := range order {
		normalKeys[pairKey(f)] = f
	}
	for _, i := range damaged {
		it := items[i]
		if _, isNormal := byNormal[it.File]; isNormal {
			// The same file is listed again with a "Damaged" caption
			// (e.g. 525 Ship Matsuwa Setsubun 2020.png): it is not a damaged image.
			continue
		}
		normal := ov.Pairs[it.File]
		if normal == "" {
			normal = normalKeys[pairKey(it.File)]
		}
		if normal == "" {
			normal = prevNormal[i]
			if g := byNormal[normal]; g != nil && g.FileDamaged != "" && g.FileDamaged != it.File {
				normal = ""
			}
		}
		if normal == "" {
			if missing := ov.MissingNormals[it.File]; missing != "" {
				g := &Graphic{FileNormal: missing, Caption: it.Caption, SeasonPage: it.Link, Events: []string{it.Event}, Source: sourceOf(it)}
				if err := decide(g, Item{Category: it.Category, Event: it.Event, File: missing, Caption: it.Caption, Link: it.Link}, idx, ov); err != nil {
					res.Problems = append(res.Problems, err.Error())
					continue
				}
				byNormal[missing] = g
				order = append(order, missing)
				normal = missing
			}
		}
		g := byNormal[normal]
		if g == nil {
			res.Problems = append(res.Problems, fmt.Sprintf("damaged image without a normal image: %q (%s)", it.File, it.Event))
			continue
		}
		if g.FileDamaged != "" && g.FileDamaged != it.File {
			res.Problems = append(res.Problems, fmt.Sprintf("two damaged images for %q: %q and %q", g.FileNormal, g.FileDamaged, it.File))
			continue
		}
		g.FileDamaged = it.File
		g.Events = appendUnique(g.Events, it.Event)
	}

	for _, f := range order {
		res.Graphics = append(res.Graphics, *byNormal[f])
	}
	for _, e := range events {
		res.Events = append(res.Events, *e)
	}
	sort.Slice(res.Events, func(i, j int) bool { return res.Events[i].Order < res.Events[j].Order })
	return res
}

func sourceOf(it Item) string {
	if it.Source == "" {
		return "enwiki"
	}
	return it.Source
}

// shipIndex looks ships up by name, ID and card number.
type shipIndex struct {
	byName   map[string]ShipRef
	byID     map[int]ShipRef
	bySort   map[int]ShipRef
	byLength []string // names, longest first, so "Akagi Kai Ni" wins over "Akagi"
}

func newShipIndex(ships []ShipRef) *shipIndex {
	idx := &shipIndex{byName: map[string]ShipRef{}, byID: map[int]ShipRef{}, bySort: map[int]ShipRef{}}
	for _, s := range ships {
		idx.byName[s.NameEn] = s
		idx.byID[s.ID] = s
		if s.SortNo != 0 {
			idx.bySort[s.SortNo] = s
		}
		idx.byLength = append(idx.byLength, s.NameEn)
	}
	sort.Slice(idx.byLength, func(i, j int) bool {
		a, b := idx.byLength[i], idx.byLength[j]
		if len(a) != len(b) {
			return len(a) > len(b)
		}
		return a < b
	})
	return idx
}

func (x *shipIndex) known(name string) bool {
	_, ok := x.byName[name]
	return ok
}

// namePrefix returns the longest ship name that s starts with
// (followed by a space or the end), or "".
func (x *shipIndex) namePrefix(s string) string {
	for _, n := range x.byLength {
		if s == n || strings.HasPrefix(s, n+" ") {
			return n
		}
	}
	return ""
}

// root returns the first remodel stage of a ship line.
func (x *shipIndex) root(name string) string {
	seen := map[string]bool{}
	for {
		s, ok := x.byName[name]
		if !ok || s.RemodelFrom == "" || seen[name] {
			return name
		}
		seen[name] = true
		name = s.RemodelFrom
	}
}

// fromNumberedFile reads "<number> Ship [Full ]<name> ..." file names.
// The number is usually the ship ID but sometimes the card number, so it
// is checked against the name in the file: the ship whose ID (or else card
// number) is the number and that is of the named ship's line wins; when
// neither is, the named ship; without a name, the ship with that ID.
func (x *shipIndex) fromNumberedFile(file string) (string, bool) {
	m := reShipID.FindStringSubmatch(file)
	if m == nil {
		return "", false
	}
	n, _ := strconv.Atoi(m[1])
	rest := strings.TrimPrefix(strings.TrimPrefix(file, m[0]), "Full ")
	named := x.namePrefix(rest)
	byID, okID := x.byID[n]
	bySort, okSort := x.bySort[n]
	switch {
	case named == "":
		if okID {
			return byID.NameEn, true
		}
		return "", false
	case okID && x.root(byID.NameEn) == x.root(named):
		return byID.NameEn, true
	case okSort && x.root(bySort.NameEn) == x.root(named):
		return bySort.NameEn, true
	default:
		return named, true
	}
}

// isDamaged tells whether an image is a damaged one. The file name decides
// when it says so ("Damaged", "dmg") or when it is a new-style
// "<ship> Full ..." name; otherwise old file names such as "56 xmas2.png"
// carry the information only in the caption ("Naka 2013 Damaged").
func isDamaged(it Item) bool {
	if reDamaged.MatchString(it.File) {
		return true
	}
	if reFullFile.MatchString(it.File) {
		return false
	}
	return reCapDamage.MatchString(it.Caption)
}

func pairKey(file string) string {
	s := strings.ToLower(reDamaged.ReplaceAllString(file, ""))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func decide(g *Graphic, it Item, idx *shipIndex, ov Overrides) error {
	fo := ov.Files[it.File]

	// Ship or NPC.
	switch {
	case fo.Ship != "":
		if _, ok := idx.byName[fo.Ship]; !ok {
			return fmt.Errorf("override for %q names unknown ship %q", it.File, fo.Ship)
		}
		g.Kind, g.Ship, g.ShipBy = "ship", fo.Ship, "override"
	case strings.HasPrefix(it.File, "NPC Ship "):
		m := reNPC.FindStringSubmatch(it.File)
		if m == nil {
			return fmt.Errorf("cannot read the NPC name of %q", it.File)
		}
		g.Kind, g.NPC = "npc", m[1]
	case reNPCInName.MatchString(it.File): // e.g. "Ooyodo NPC Spring.png"
		g.Kind, g.NPC = "npc", reNPCInName.FindStringSubmatch(it.File)[1]
	default:
		if m := reFullFile.FindStringSubmatch(it.File); m != nil && idx.known(m[1]) {
			g.Kind, g.Ship, g.ShipBy = "ship", m[1], "file"
			break
		}
		if name, ok := idx.fromNumberedFile(it.File); ok {
			g.Kind, g.Ship, g.ShipBy = "ship", name, "id"
			break
		}
		if n := idx.namePrefix(it.Caption); n != "" {
			g.Kind, g.Ship, g.ShipBy = "ship", n, "caption"
		}
		if g.Kind == "" {
			return fmt.Errorf("cannot decide the ship of %q (caption %q, event %s)", it.File, it.Caption, it.Event)
		}
	}

	// Year.
	switch {
	case fo.Year != 0:
		g.Year = fo.Year
	default:
		g.Year = yearOf(it, ov)
		if g.Year == 0 {
			return fmt.Errorf("cannot decide the year of %q (caption %q, page %q)", it.File, it.Caption, it.Link)
		}
	}
	return nil
}

// yearOf looks for a year in the caption, the file name and the linked page,
// then in the page year overrides, then in "Nth Anniversary" (KanColle
// started in 2013, so the Nth anniversary is in 2013+N).
func yearOf(it Item, ov Overrides) int {
	for _, s := range []string{it.Caption, it.File, it.Link} {
		if m := reYear.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			return y
		}
	}
	if y := ov.PageYears[it.Link]; y != 0 {
		return y
	}
	for _, s := range []string{it.Link, it.File} {
		if m := reAnniv.FindStringSubmatch(s); m != nil {
			for i, o := range ordinals {
				if strings.EqualFold(o, m[1]) {
					return 2013 + i + 1
				}
			}
		}
		if m := reAnnivNum.FindStringSubmatch(s); m != nil {
			n, _ := strconv.Atoi(m[1])
			return 2013 + n
		}
	}
	return 0
}

func appendUnique(list []string, s string) []string {
	for _, x := range list {
		if x == s {
			return list
		}
	}
	return append(list, s)
}
