package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWikiKey(t *testing.T) {
	cases := map[string]string{
		"Akagi/Kai":    "Akagi Kai",
		"Akagi/":       "Akagi",
		"Akagi/Kai Ni": "Akagi Kai Ni",
	}
	for in, want := range cases {
		if got := wikiKey(in); got != want {
			t.Errorf("wikiKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadShips(t *testing.T) {
	dir := t.TempDir()
	shipJSON := `{
		"Akagi": {"_api_id": 83, "_name": "Akagi", "_suffix": false, "_japanese_name": "赤城", "_reading": "あかぎ", "_remodel_from": false},
		"Akagi Kai": {"_api_id": 277, "_name": "Akagi", "_suffix": "Kai", "_japanese_name": "赤城改", "_reading": false, "_remodel_from": "Akagi/"}
	}`
	start2JSON := `{"api_data": {
		"api_mst_ship": [{"api_id": 83, "api_stype": 11, "api_sortno": 6}, {"api_id": 277, "api_stype": 11, "api_sortno": 106}],
		"api_mst_stype": [{"api_id": 11, "api_name": "正規空母"}]
	}}`
	shipPath := filepath.Join(dir, "ship.json")
	start2Path := filepath.Join(dir, "start2.json")
	if err := os.WriteFile(shipPath, []byte(shipJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(start2Path, []byte(start2JSON), 0o600); err != nil {
		t.Fatal(err)
	}

	ships, err := LoadShips(shipPath, start2Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ships) != 2 {
		t.Fatalf("got %d ships, want 2", len(ships))
	}
	akagi, kai := ships[0], ships[1]
	if akagi.ID != 83 || akagi.RemodelFromID != 0 || akagi.ShipTypeName != "正規空母" {
		t.Errorf("Akagi = %+v", akagi)
	}
	if kai.ID != 277 || kai.RemodelFromID != 83 || kai.NameJa != "赤城改" || kai.SortNo != 106 || kai.Reading != "" {
		t.Errorf("Akagi Kai = %+v", kai)
	}
}

func TestLoadShipsUnwrappedStart2(t *testing.T) {
	dir := t.TempDir()
	shipPath := filepath.Join(dir, "ship.json")
	start2Path := filepath.Join(dir, "start2.json")
	_ = os.WriteFile(shipPath, []byte(`{"X": {"_api_id": 2, "_name": "X", "_suffix": false, "_japanese_name": "X", "_remodel_from": false}}`), 0o600)
	_ = os.WriteFile(start2Path, []byte(`{"api_mst_ship": [{"api_id": 2, "api_stype": 2}], "api_mst_stype": [{"api_id": 2, "api_name": "駆逐艦"}]}`), 0o600)
	ships, err := LoadShips(shipPath, start2Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ships) != 1 || ships[0].ShipTypeName != "駆逐艦" {
		t.Errorf("ships = %+v", ships)
	}
}

func TestLoadShipsUnknownRemodelSource(t *testing.T) {
	dir := t.TempDir()
	shipPath := filepath.Join(dir, "ship.json")
	start2Path := filepath.Join(dir, "start2.json")
	_ = os.WriteFile(shipPath, []byte(`{"X Kai": {"_api_id": 2, "_name": "X", "_suffix": "Kai", "_japanese_name": "X改", "_remodel_from": "X/"}}`), 0o600)
	_ = os.WriteFile(start2Path, []byte(`{"api_data": {"api_mst_ship": [{"api_id": 2, "api_stype": 2}], "api_mst_stype": [{"api_id": 2, "api_name": "駆逐艦"}]}}`), 0o600)
	if _, err := LoadShips(shipPath, start2Path); err == nil {
		t.Fatal("want error for missing remodel source")
	}
}
