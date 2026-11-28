package api

import (
	"fmt"
	"net/url"
	"strconv"
)

// Filter is the query of GET /api/graphics. Zero values mean "any".
type Filter struct {
	Category   string // spring, summer, autumn, winter, other
	SectionID  int
	Year       int
	ShipTypeID int
	ShipID     int // any stage of a ship line matches all stages of that line
	Kind       string
	Costume    string
	Mode       string
}

var categories = map[string]bool{"spring": true, "summer": true, "autumn": true, "winter": true, "other": true}

// ParseFilter reads and checks the query parameters.
func ParseFilter(q url.Values) (Filter, error) {
	var f Filter
	for key := range q {
		switch key {
		case "category", "section", "year", "ship_type", "ship", "kind", "costume", "mode":
		default:
			return f, fmt.Errorf("unknown parameter %q", key)
		}
	}
	f.Category = q.Get("category")
	if f.Category != "" && !categories[f.Category] {
		return f, fmt.Errorf("category must be one of spring, summer, autumn, winter, other")
	}
	f.Costume = q.Get("costume")
	f.Mode = q.Get("mode")
	f.Kind = q.Get("kind")
	if f.Kind != "" && f.Kind != "ship" && f.Kind != "npc" {
		return f, fmt.Errorf("kind must be ship or npc")
	}
	ints := []struct {
		key string
		dst *int
	}{{"section", &f.SectionID}, {"year", &f.Year}, {"ship_type", &f.ShipTypeID}, {"ship", &f.ShipID}}
	for _, p := range ints {
		s := q.Get(p.key)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 {
			return f, fmt.Errorf("%s must be a positive integer", p.key)
		}
		*p.dst = n
	}
	return f, nil
}

// Apply returns the graphics that match. baseOf maps a ship ID to the
// first stage of its line (0 when the ship is unknown).
func (f Filter) Apply(graphics []*Graphic, baseOf func(int) int) []*Graphic {
	base := 0
	if f.ShipID != 0 {
		base = baseOf(f.ShipID)
		if base == 0 {
			return []*Graphic{}
		}
	}
	out := []*Graphic{}
	for _, g := range graphics {
		switch {
		case f.Kind != "" && g.Kind != f.Kind,
			f.Year != 0 && g.Year != f.Year,
			f.SectionID != 0 && g.SectionID != f.SectionID,
			f.Costume != "" && g.Costume != f.Costume,
			f.Mode != "" && g.ModeJa != f.Mode,
			f.Category != "" && (g.section == nil || g.section.Category != f.Category),
			f.ShipTypeID != 0 && (g.Ship == nil || g.Ship.ShipTypeID != f.ShipTypeID),
			base != 0 && (g.Ship == nil || g.Ship.BaseID != base):
			continue
		}
		out = append(out, g)
	}
	return out
}
