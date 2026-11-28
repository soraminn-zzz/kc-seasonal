package seasonal

import (
	"testing"

	"kc-seasonal/internal/wikiwiki"
)

func TestClassify(t *testing.T) {
	ships := []ShipRef{
		{ID: 15, SortNo: 15, NameEn: "Akebono", NameJa: "曙"},
		{ID: 231, SortNo: 115, NameEn: "Akebono Kai", NameJa: "曙改", RemodelFrom: "Akebono"},
		{ID: 70, SortNo: 51, NameEn: "Mogami", NameJa: "最上"},
		{ID: 73, SortNo: 101, NameEn: "Mogami Kai", NameJa: "最上改", RemodelFrom: "Mogami"},
	}
	graphics := []Graphic{
		// Caption said "Akebono"; the Japanese wiki says 曙改 -> stage changes.
		{Kind: "ship", Ship: "Akebono", ShipBy: "caption", Year: 2020, FileNormal: "Akebono Anniv.png", Events: []string{"Anniversary"}},
		// Caption and card number 101 both say Mogami Kai -> stage kept.
		{Kind: "ship", Ship: "Mogami Kai", ShipBy: "caption", Year: 2018, FileNormal: "KanMusu101Surigao.png", Events: []string{"Final Battle"}},
		// Yukata on the English wiki is autumn on the Japanese wiki.
		{Kind: "ship", Ship: "Mogami", ShipBy: "file", Year: 2022, FileNormal: "Mogami Full Yukata 2022.png", Events: []string{"Yukata Mode"}},
		// No entry: first section of the map.
		{Kind: "npc", NPC: "Mamiya", Year: 2016, FileNormal: "NPC.png", Events: []string{"Swimsuit Mode"}},
	}
	entries := []wikiwiki.Entry{
		{Group: "期間限定グラフィック", Section: "春の花束(周年記念)", Year: 2020, Name: "曙改", Mode: "春の花束mode"},
		{Group: "期間限定グラフィック", Section: "秋季", Year: 2022, Name: "最上", Mode: "浴衣mode"},
		{Group: "イベント・コラボ限定グラフィック", Section: "決戦イベント", Year: 2018, Name: "最上", Mode: "スリガオ海峡突入mode"},
		{Group: "イベント・コラボ限定グラフィック", Section: "決戦イベント", Year: 2018, Name: "大鯨/龍鳳", Mode: "x"},
	}
	ov := Overrides{
		SectionMap: map[string][]string{
			"Anniversary": {"春の花束(周年記念)"}, "Final Battle": {"決戦イベント"},
			"Yukata Mode": {"秋季", "夏季"}, "Swimsuit Mode": {"夏季"},
		},
		SectionCategories: map[string]string{"春の花束(周年記念)": "spring", "秋季": "autumn", "夏季": "summer", "決戦イベント": "other"},
	}
	sections, st, err := Classify(graphics, entries, ships, ov)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ ship, section, mode string }{
		{"Akebono Kai", "春の花束(周年記念)", "春の花束mode"},
		{"Mogami Kai", "決戦イベント", "スリガオ海峡突入mode"},
		{"Mogami", "秋季", "浴衣mode"},
		{"", "夏季", ""},
	}
	for i, w := range want {
		g := graphics[i]
		if g.Ship != w.ship || g.Section != w.section || g.Mode != w.mode {
			t.Errorf("graphic %d = %s / %s / %s, want %+v", i, g.Ship, g.Section, g.Mode, w)
		}
	}
	if st.Matched != 3 || st.Unmatched != 1 || len(st.StageChanged) != 1 || len(st.UnknownNames) != 1 {
		t.Errorf("stats = %+v", st)
	}
	if len(sections) != 4 || sections[0].NameJa != "春の花束(周年記念)" {
		t.Errorf("sections = %+v", sections)
	}
}
