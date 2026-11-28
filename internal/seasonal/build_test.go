package seasonal

import (
	"strings"
	"testing"
)

var testShips = []ShipRef{
	{ID: 83, SortNo: 6, NameEn: "Akagi"},
	{ID: 277, SortNo: 106, NameEn: "Akagi Kai", RemodelFrom: "Akagi"},
	{ID: 56, SortNo: 56, NameEn: "Naka"},
	{ID: 900, NameEn: "Ukuru"},
	{ID: 901, NameEn: "Washington Kai"},
	{ID: 902, NameEn: "Richard P. Leary"},
	{ID: 414, SortNo: 214, NameEn: "Yamagumo"},
	{ID: 614, SortNo: 414, NameEn: "Grecale"},
}

func TestBuild(t *testing.T) {
	items := []Item{
		// New-style file name decides the ship; damaged right after.
		{Category: "Summer", Event: "Swimsuit Mode", File: "Akagi Kai Full Summer 2024.png", Caption: "Akagi Kai 2024", Link: "Seasonal/Summer_2024"},
		{Category: "Summer", Event: "Swimsuit Mode", File: "Akagi Kai Full Summer 2024 Damaged.png", Caption: "Akagi Kai 2024 Damaged", Link: "Seasonal/Summer_2024"},
		// Special attack cut-ins are skipped.
		{Category: "Summer", Event: "Swimsuit Mode", File: "Akagi Special Attack Summer 2024.png", Caption: "Akagi 2024"},
		// Old-style names: ship from the caption, damaged only in the caption.
		{Category: "Winter", Event: "Christmas", File: "56 xmas1.png", Caption: "Naka 2013", Link: "Seasonal/Christmas_2013"},
		{Category: "Winter", Event: "Christmas", File: "56 xmas2.png", Caption: "Naka 2013 Damaged", Link: "Seasonal/Christmas_2013"},
		// Damaged listed before its normal image; new-style normal with a wrong caption.
		{Category: "Winter", Event: "Christmas", File: "Ukuru Full Christmas 2022 Damaged.png", Caption: "Ukuru 2022"},
		{Category: "Winter", Event: "Christmas", File: "Ukuru Full Christmas 2022.png", Caption: "Ukuru 2022 Damaged"},
		// Same normal image under another event: one graphic, two events.
		{Category: "Others", Event: "Final Battle", File: "Akagi Kai Full Summer 2024.png", Caption: "Akagi Kai 2024"},
		// NPC.
		{Category: "Summer", Event: "Swimsuit Mode", File: "NPC Ship Organize Mamiya Summer 2016.png", Caption: "Mamiya 2016"},
		// Year from "Nth Anniversary" in the linked page.
		{Category: "Spring", Event: "Anniversary", File: "KanMusu83Anniv.png", Caption: "Akagi", Link: "Seasonal/Eleventh_Anniversary"},
		// Normal image missing from the page, given in the overrides.
		{Category: "Winter", Event: "Valentine's Day", File: "Washington Kai Full Valentines 2024 Damaged.png", Caption: "Washington Kai 2024 Damaged"},
		// "<ship ID> Ship ..." decides the ship by ID, over the caption.
		{Category: "Spring", Event: "Anniversary", File: "277 Ship Full Akagi Spring 2020.png", Caption: "Akagi 2020"},
		// "<number> Ship <name>": the number is Grecale's card number, not
		// the ship ID 414 (Yamagumo); the name decides.
		{Category: "Winter", Event: "Valentine's Day", File: "414 Ship Grecale Valentines 2020.png", Caption: "Grecale 2020"},
		// The same file listed again with a "Damaged" caption is not a damaged image.
		{Category: "Winter", Event: "Christmas", File: "56 xmas1.png", Caption: "Naka 2013 Damaged"},
		// Ship fixed by an override.
		{Category: "Autumn", Event: "Halloween", File: "Richard P.Leary Full Fall 2025.png", Caption: "Richard P.Leary 2025"},
	}
	ov := Overrides{
		Files:          map[string]FileOverride{"Richard P.Leary Full Fall 2025.png": {Ship: "Richard P. Leary"}},
		MissingNormals: map[string]string{"Washington Kai Full Valentines 2024 Damaged.png": "Washington Kai Full Valentines 2024.png"},
	}

	res := Build(items, testShips, ov)
	if len(res.Problems) > 0 {
		t.Fatalf("problems: %v", res.Problems)
	}
	if len(res.Skipped) != 1 {
		t.Errorf("skipped = %v, want the special attack image", res.Skipped)
	}
	got := map[string]Graphic{}
	for _, g := range res.Graphics {
		got[g.FileNormal] = g
	}
	if len(got) != 9 {
		t.Fatalf("got %d graphics, want 9: %+v", len(got), res.Graphics)
	}

	check := func(file, kind, who string, year int, damaged string) {
		t.Helper()
		g, ok := got[file]
		if !ok {
			t.Errorf("no graphic for %q", file)
			return
		}
		name := g.Ship
		if kind == "npc" {
			name = g.NPC
		}
		if g.Kind != kind || name != who || g.Year != year || g.FileDamaged != damaged {
			t.Errorf("%q = %+v, want %s %s %d damaged %q", file, g, kind, who, year, damaged)
		}
	}
	check("Akagi Kai Full Summer 2024.png", "ship", "Akagi Kai", 2024, "Akagi Kai Full Summer 2024 Damaged.png")
	check("56 xmas1.png", "ship", "Naka", 2013, "56 xmas2.png")
	check("Ukuru Full Christmas 2022.png", "ship", "Ukuru", 2022, "Ukuru Full Christmas 2022 Damaged.png")
	check("NPC Ship Organize Mamiya Summer 2016.png", "npc", "Mamiya", 2016, "")
	check("KanMusu83Anniv.png", "ship", "Akagi", 2024, "")
	check("Washington Kai Full Valentines 2024.png", "ship", "Washington Kai", 2024, "Washington Kai Full Valentines 2024 Damaged.png")
	check("Richard P.Leary Full Fall 2025.png", "ship", "Richard P. Leary", 2025, "")
	check("277 Ship Full Akagi Spring 2020.png", "ship", "Akagi Kai", 2020, "")
	check("414 Ship Grecale Valentines 2020.png", "ship", "Grecale", 2020, "")

	if ev := got["Akagi Kai Full Summer 2024.png"].Events; strings.Join(ev, ",") != "Swimsuit Mode,Final Battle" {
		t.Errorf("events = %v", ev)
	}
	if got["56 xmas1.png"].ShipBy != "caption" || got["Akagi Kai Full Summer 2024.png"].ShipBy != "file" {
		t.Error("ShipBy not recorded")
	}
	for _, e := range res.Events {
		if e.NameEn == "Christmas" && e.Category != "winter" {
			t.Errorf("Christmas event = %+v", e)
		}
	}
}

func TestBuildProblems(t *testing.T) {
	items := []Item{
		{Category: "Summer", Event: "Swimsuit Mode", File: "Unknown Girl Summer.png", Caption: "Unknown Girl 2020"},
		{Category: "Summer", Event: "Swimsuit Mode", File: "Akagi Full Summer.png", Caption: "Akagi"},
		{Category: "Summer", Event: "Yukata Mode", File: "Akagi Full Yukata 2020 Damaged.png", Caption: "Akagi 2020 Damaged"},
	}
	res := Build(items, testShips, Overrides{})
	if len(res.Problems) != 3 {
		t.Fatalf("want 3 problems (unknown ship, no year, no normal image), got %v", res.Problems)
	}
}

func TestCostumesIndex(t *testing.T) {
	var c Costumes
	c.Groups = append(c.Groups, struct {
		Name  string   `json:"name"`
		Modes []string `json:"modes"`
	}{"巫女", []string{"巫女mode", "御神酒mode"}})
	idx, err := c.Index()
	if err != nil || idx["御神酒mode"].Name != "巫女" || idx["御神酒mode"].Order != 1 {
		t.Fatalf("idx = %v, %v", idx, err)
	}
	c.Groups = append(c.Groups, struct {
		Name  string   `json:"name"`
		Modes []string `json:"modes"`
	}{"晴れ着", []string{"巫女mode"}})
	if _, err := c.Index(); err == nil {
		t.Fatal("want error for a mode in two groups")
	}
}
