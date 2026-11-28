// Package api serves the read-only JSON API of the seasonal graphics site.
package api

// Ship is a ship girl at one remodel stage.
type Ship struct {
	ID           int    `json:"id"`
	NameJa       string `json:"name_ja"`
	NameEn       string `json:"name_en"`
	ShipTypeID   int    `json:"ship_type_id"`
	ShipTypeName string `json:"ship_type_name"`
	SortNo       int    `json:"sort_no"`
	// BaseID is the first remodel stage of the ship's line; graphics of
	// all stages of a line share it, so they can be shown together.
	BaseID int `json:"base_id"`
	// GraphicCount is the number of seasonal graphics of this stage.
	GraphicCount int `json:"graphic_count"`

	remodelFrom int
}

// Section is a group of graphics as the Japanese wiki sorts them.
type Section struct {
	ID           int    `json:"id"`
	NameJa       string `json:"name_ja"`
	GroupJa      string `json:"group_ja"`
	Category     string `json:"category"` // spring, summer, autumn, winter, other
	SortOrder    int    `json:"sort_order"`
	GraphicCount int    `json:"graphic_count"`
}

// Image is one stored image of a graphic.
type Image struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Images holds the full-size image and the thumbnail of one variant.
type Images struct {
	Full  *Image `json:"full,omitempty"`
	Thumb *Image `json:"thumb,omitempty"`
}

// Graphic is one seasonal graphic.
type Graphic struct {
	ID        int    `json:"id"`
	Kind      string `json:"kind"` // ship or npc
	Ship      *Ship  `json:"ship,omitempty"`
	NPCName   string `json:"npc_name,omitempty"`
	Year      int    `json:"year"`
	SectionID int    `json:"section_id"`
	ModeJa    string `json:"mode_ja,omitempty"`
	Costume   string `json:"costume"`
	// SameImageAs is the first graphic of a group of remodel stages with
	// the same picture (0 when the graphic is not in such a group).
	SameImageAs  int      `json:"same_image_as,omitempty"`
	Normal       Images   `json:"normal"`
	Damaged      *Images  `json:"damaged,omitempty"`
	Related      []int    `json:"related,omitempty"` // other graphics of the same ship line (detail only)
	section      *Section // for filtering
	costumeOrder int
}

// Costume is a group of mode names (e.g. 巫女: 巫女mode, 御神酒mode).
type Costume struct {
	Name         string `json:"name"`
	Order        int    `json:"order"`
	GraphicCount int    `json:"graphic_count"`
}
