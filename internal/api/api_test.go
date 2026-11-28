package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type fakeLoader struct{ d *Data }

func (f fakeLoader) Load(context.Context) (*Data, error) { return f.d, nil }

func testData() *Data {
	summer := &Section{ID: 1, NameJa: "夏季", Category: "summer", SortOrder: 9}
	xmas := &Section{ID: 2, NameJa: "クリスマス", Category: "winter", SortOrder: 11}
	akagi := &Ship{ID: 83, NameJa: "赤城", ShipTypeID: 11, SortNo: 6, BaseID: 83}
	akagiKai := &Ship{ID: 277, NameJa: "赤城改", ShipTypeID: 11, SortNo: 106, BaseID: 83, remodelFrom: 83}
	naka := &Ship{ID: 56, NameJa: "那珂", ShipTypeID: 3, SortNo: 56, BaseID: 56}
	g := func(id int, sh *Ship, year int, sec *Section) *Graphic {
		costume := "Xmas"
		if sec == summer {
			costume = "水着"
		}
		gr := &Graphic{
			ID: id, Kind: "ship", Ship: sh, Year: year, SectionID: sec.ID, section: sec, Costume: costume,
			Normal: Images{Full: &Image{URL: "/images/full/x.png"}},
		}
		sh.GraphicCount++
		sec.GraphicCount++
		return gr
	}
	npc := &Graphic{ID: 9, Kind: "npc", NPCName: "Mamiya", Year: 2016, SectionID: 1, section: summer}
	summer.GraphicCount++
	return &Data{
		Ships:    []*Ship{akagi, naka, akagiKai},
		Sections: []*Section{summer, xmas},
		Graphics: []*Graphic{g(1, akagi, 2020, summer), g(2, akagiKai, 2021, xmas), g(3, naka, 2013, xmas), npc},
	}
}

func TestParseFilter(t *testing.T) {
	f, err := ParseFilter(url.Values{"year": {"2020"}, "category": {"summer"}, "ship": {"277"}})
	if err != nil || f.Year != 2020 || f.Category != "summer" || f.ShipID != 277 {
		t.Fatalf("got %+v, %v", f, err)
	}
	for _, bad := range []url.Values{{"year": {"x"}}, {"year": {"-1"}}, {"category": {"rainy"}}, {"kind": {"x"}}, {"page": {"1"}}} {
		if _, err := ParseFilter(bad); err == nil {
			t.Errorf("want error for %v", bad)
		}
	}
}

func TestFilterApply(t *testing.T) {
	d := testData()
	base := baseFunc(d)
	ids := func(f Filter) []int {
		var out []int
		for _, g := range f.Apply(d.Graphics, base) {
			out = append(out, g.ID)
		}
		return out
	}
	cases := []struct {
		f    Filter
		want []int
	}{
		{Filter{ShipID: 277}, []int{1, 2}}, // any stage gives the whole line
		{Filter{Category: "winter"}, []int{2, 3}},
		{Filter{Year: 2016, Kind: "npc"}, []int{9}},
		{Filter{ShipTypeID: 3}, []int{3}},
		{Filter{SectionID: 1, Kind: "ship"}, []int{1}},
		{Filter{ShipID: 999}, nil},
		{Filter{Costume: "水着"}, []int{1}},
	}
	for _, c := range cases {
		got := ids(c.f)
		if len(got) != len(c.want) {
			t.Errorf("%+v: got %v, want %v", c.f, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%+v: got %v, want %v", c.f, got, c.want)
			}
		}
	}
}

func TestHandler(t *testing.T) {
	h := Handler(fakeLoader{testData()}, "")
	get := func(path string, hdr ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if len(hdr) == 2 {
			req.Header.Set(hdr[0], hdr[1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := get("/api/graphics?ship=83")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var list struct {
		Count    int       `json:"count"`
		Graphics []Graphic `json:"graphics"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || list.Count != 2 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" || rec.Header().Get("Cache-Control") == "" {
		t.Error("missing ETag or Cache-Control")
	}
	if rec := get("/api/graphics?ship=83", "If-None-Match", etag); rec.Code != http.StatusNotModified {
		t.Errorf("If-None-Match: status %d", rec.Code)
	}

	rec = get("/api/graphics/1")
	var detail Graphic
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil || len(detail.Related) != 1 || detail.Related[0] != 2 {
		t.Errorf("detail = %+v, %v", detail, err)
	}

	for path, want := range map[string]int{
		"/api/graphics/100":    http.StatusNotFound,
		"/api/graphics/abc":    http.StatusBadRequest,
		"/api/graphics?year=x": http.StatusBadRequest,
		"/api/nothing":         http.StatusNotFound,
		"/api/sections":        http.StatusOK,
		"/api/ships":           http.StatusOK,
	} {
		if rec := get(path); rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
	}

	rec = get("/api/ships")
	var ships struct {
		Count int `json:"count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ships)
	if ships.Count != 3 {
		t.Errorf("ships count = %d, want 3 (lines with graphics)", ships.Count)
	}
}

func TestGzip(t *testing.T) {
	saved := gzipMinSize
	gzipMinSize = 0
	defer func() { gzipMinSize = saved }()
	h := Handler(fakeLoader{testData()}, "")
	req := httptest.NewRequest(http.MethodGet, "/api/graphics", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("not gzipped: %v", rec.Header())
	}
	plain := httptest.NewRecorder()
	h.ServeHTTP(plain, httptest.NewRequest(http.MethodGet, "/api/graphics", nil))
	if plain.Header().Get("ETag") == rec.Header().Get("ETag") {
		t.Error("gzip and plain responses share an ETag")
	}
	if acceptsGzip("gzip;q=0") || !acceptsGzip("br, gzip") {
		t.Error("acceptsGzip")
	}
}
