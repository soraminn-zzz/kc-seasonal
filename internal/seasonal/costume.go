package seasonal

import "fmt"

// Costumes groups mode names into costumes (data/costumes.json), the top
// level the site sorts graphics by.
type Costumes struct {
	Groups []struct {
		Name  string   `json:"name"`
		Modes []string `json:"modes"`
	} `json:"groups"`
}

// OtherCostume is used for a mode no group lists.
const OtherCostume = "その他"

// Index checks that every mode belongs to one group and returns a lookup
// from mode name to (costume name, order starting at 1).
func (c Costumes) Index() (map[string]Costume, error) {
	idx := map[string]Costume{}
	for i, g := range c.Groups {
		for _, m := range g.Modes {
			if prev, dup := idx[m]; dup {
				return nil, fmt.Errorf("costumes: mode %q is in both %q and %q", m, prev.Name, g.Name)
			}
			idx[m] = Costume{Name: g.Name, Order: i + 1}
		}
	}
	return idx, nil
}

// OrderOf returns the order of a costume name, or after all groups.
func (c Costumes) OrderOf(name string) int {
	for i, g := range c.Groups {
		if g.Name == name {
			return i + 1
		}
	}
	return len(c.Groups) + 1
}

// Costume is a costume name and its display order.
type Costume struct {
	Name  string
	Order int
}
