// Package source reads the downloaded source data files.
package source

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Ship is one remodel stage of a ship girl, merged from the wiki ship data
// (names, remodel chain) and api_start2 (ship type, card order).
type Ship struct {
	ID            int
	NameJa        string
	NameEn        string
	Reading       string
	ShipTypeID    int
	ShipTypeName  string
	RemodelFromID int // 0 when the ship is not a remodel
	SortNo        int
}

type wikiShip struct {
	APIID        int    `json:"_api_id"`
	Name         string `json:"_name"`
	Suffix       any    `json:"_suffix"` // string, or false when there is none
	JapaneseName string `json:"_japanese_name"`
	Reading      any    `json:"_reading"`      // string, or false when unknown
	RemodelFrom  any    `json:"_remodel_from"` // "Name/Suffix", or false
}

type start2Data struct {
	Ships []struct {
		ID     int `json:"api_id"`
		SType  int `json:"api_stype"`
		SortNo int `json:"api_sortno"`
	} `json:"api_mst_ship"`
	STypes []struct {
		ID   int    `json:"api_id"`
		Name string `json:"api_name"`
	} `json:"api_mst_stype"`
}

// start2 accepts both the raw API response ({"api_data": {...}}) and the
// unwrapped form used by Tibowl/api_start2 ({"api_mst_ship": ...}).
type start2 struct {
	APIData *start2Data `json:"api_data"`
	start2Data
}

func (s *start2) data() *start2Data {
	if s.APIData != nil {
		return s.APIData
	}
	return &s.start2Data
}

// wikiKey turns the wiki's "Name/Suffix" reference into the ship.json key
// ("Akagi/Kai" -> "Akagi Kai", "Akagi/" -> "Akagi").
func wikiKey(ref string) string {
	name, suffix, _ := strings.Cut(ref, "/")
	if suffix == "" {
		return name
	}
	return name + " " + suffix
}

// LoadShips reads kcwiki's wiki/ship.json and an api_start2 JSON file.
// Every wiki ship must exist in api_start2, and every remodel source must
// exist in the wiki data; otherwise it returns an error.
func LoadShips(shipJSONPath, start2Path string) ([]Ship, error) {
	var wiki map[string]wikiShip
	if err := readJSON(shipJSONPath, &wiki); err != nil {
		return nil, err
	}
	var raw start2
	if err := readJSON(start2Path, &raw); err != nil {
		return nil, err
	}
	s2 := raw.data()
	if len(s2.Ships) == 0 {
		return nil, fmt.Errorf("%s has no api_mst_ship", start2Path)
	}

	stypeNames := make(map[int]string, len(s2.STypes))
	for _, t := range s2.STypes {
		stypeNames[t.ID] = t.Name
	}
	type master struct{ stype, sortNo int }
	masters := make(map[int]master, len(s2.Ships))
	for _, m := range s2.Ships {
		masters[m.ID] = master{m.SType, m.SortNo}
	}

	keys := make([]string, 0, len(wiki))
	for k := range wiki {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	ships := make([]Ship, 0, len(wiki))
	for _, key := range keys {
		w := wiki[key]
		if w.APIID == 0 {
			return nil, fmt.Errorf("ship %q has no _api_id", key)
		}
		m, ok := masters[w.APIID]
		if !ok {
			return nil, fmt.Errorf("ship %q (id %d) is not in api_start2", key, w.APIID)
		}
		stypeName, ok := stypeNames[m.stype]
		if !ok {
			return nil, fmt.Errorf("ship %q has unknown ship type %d", key, m.stype)
		}
		ship := Ship{
			ID:           w.APIID,
			NameJa:       w.JapaneseName,
			NameEn:       key,
			Reading:      stringOr(w.Reading),
			ShipTypeID:   m.stype,
			ShipTypeName: stypeName,
			SortNo:       m.sortNo,
		}
		if ref, ok := w.RemodelFrom.(string); ok && ref != "" {
			from, ok := wiki[wikiKey(ref)]
			if !ok {
				return nil, fmt.Errorf("ship %q: remodel source %q not found", key, ref)
			}
			ship.RemodelFromID = from.APIID
		}
		ships = append(ships, ship)
	}
	return ships, nil
}

// stringOr returns v if it is a string, or "" (the wiki uses false for missing values).
func stringOr(v any) string {
	s, _ := v.(string)
	return s
}

func readJSON(path string, v any) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
