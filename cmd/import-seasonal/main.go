// Command import-seasonal builds the seasonal graphics and upserts them with
// their sections. Run import-ships first. Running it again with the same
// pages changes nothing.
//
// Sources (each cached in data/sources/, fetched only when the cache is
// missing or -refresh is given; one request each):
//   - English KanColle Wiki "Seasonal" page: the images (files, captions, years)
//   - Japanese wiki "艦娘カード一覧(期間限定グラフィック)": sections, mode
//     names and remodel stages (text only)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kc-seasonal/internal/db"
	"kc-seasonal/internal/seasonal"
	"kc-seasonal/internal/wiki"
	"kc-seasonal/internal/wikiwiki"
)

const userAgent = "kc-seasonal/0.1 (fan site data importer; one request per run)"

func main() {
	cache := flag.String("html", "data/sources/seasonal.html", "cached rendered HTML of the English wiki's Seasonal page")
	jaCache := flag.String("ja-html", "data/sources/wikiwiki-limited.html", "cached HTML of the Japanese wiki's limited graphics page")
	refresh := flag.Bool("refresh", false, "fetch the pages again even if the caches exist")
	overridesPath := flag.String("overrides", "data/overrides.json", "hand-written corrections")
	costumesPath := flag.String("costumes", "data/costumes.json", "mode names grouped into costumes")
	review := flag.String("review", "data/sources/review.tsv", "write graphics whose ship was decided by caption or override here")
	unusedPath := flag.String("unused", "data/sources/ja-only.tsv", "write Japanese wiki entries with no English wiki image here")
	flag.Parse()

	ctx := context.Background()
	doc, err := cached(*cache, *refresh, func() (string, error) {
		fmt.Println("fetching the Seasonal page from the English wiki")
		return wiki.NewClient(userAgent).ParsedHTML(ctx, "Seasonal")
	})
	if err != nil {
		log.Fatal(err)
	}
	jaDoc, err := cached(*jaCache, *refresh, func() (string, error) {
		fmt.Println("fetching the limited graphics page from the Japanese wiki")
		return wikiwiki.Fetch(ctx, userAgent)
	})
	if err != nil {
		log.Fatal(err)
	}
	entries, err := wikiwiki.Parse(jaDoc)
	if err != nil {
		log.Fatal(err)
	}
	var ov seasonal.Overrides
	if err := readJSON(*overridesPath, &ov); err != nil {
		log.Fatal(err)
	}
	var costumes seasonal.Costumes
	if err := readJSON(*costumesPath, &costumes); err != nil {
		log.Fatal(err)
	}
	costumeOf, err := costumes.Index()
	if err != nil {
		log.Fatal(err)
	}
	items, err := seasonal.ParseItems(doc)
	if err != nil {
		log.Fatal(err)
	}
	items = seasonal.WithExtras(items, ov)

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	shipIDs, refs, err := loadShips(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	res := seasonal.Build(items, refs, ov)
	fmt.Printf("English wiki: %d images, %d skipped, %d graphics\n", len(items), len(res.Skipped), len(res.Graphics))
	if len(res.Problems) > 0 {
		for _, p := range res.Problems {
			fmt.Fprintln(os.Stderr, "problem:", p)
		}
		log.Fatalf("%d problems; fix data/overrides.json and run again (nothing was written)", len(res.Problems))
	}

	sections, stats, err := seasonal.Classify(res.Graphics, entries, refs, ov)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Japanese wiki: %d entries; %d graphics matched (%d remodel stages changed), %d placed by section_map only; %d entries without an image; %d names not found\n",
		len(entries), stats.Matched, len(stats.StageChanged), stats.Unmatched, len(stats.EntriesUnused), len(stats.UnknownNames))
	if len(stats.UnknownNames) > 0 {
		fmt.Println("  names not found:", strings.Join(stats.UnknownNames, ", "))
	}
	if err := writeReview(*review, res.Graphics, stats.StageChanged, stats.YearChanged); err != nil {
		log.Fatal(err)
	}
	if err := writeUnused(*unusedPath, stats.EntriesUnused); err != nil {
		log.Fatal(err)
	}
	unknownModes := map[string]bool{}
	for i := range res.Graphics {
		g := &res.Graphics[i]
		c, ok := costumeOf[g.Mode]
		if !ok {
			unknownModes[g.Mode] = true
			c = seasonal.Costume{Name: seasonal.OtherCostume, Order: costumes.OrderOf(seasonal.OtherCostume)}
		}
		g.Costume, g.CostumeOrder = c.Name, c.Order
	}
	for m := range unknownModes {
		fmt.Printf("warning: mode %q is in no costume group (data/costumes.json); shown under %s\n", m, seasonal.OtherCostume)
	}

	if err := save(ctx, pool, res.Graphics, sections, shipIDs); err != nil {
		log.Fatal(err)
	}
}

// cached returns the file at path, or calls fetch and saves the result there
// when the file is missing or refresh is set.
func cached(path string, refresh bool, fetch func() (string, error)) (string, error) {
	if !refresh {
		body, err := os.ReadFile(path)
		if err == nil {
			fmt.Println("using cached", path)
			return string(body), nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}
	doc, err := fetch()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		return "", err
	}
	return doc, nil
}

func loadShips(ctx context.Context, pool *pgxpool.Pool) (map[string]int, []seasonal.ShipRef, error) {
	rows, err := pool.Query(ctx, `
		SELECT s.name_en, s.id, s.sort_no, s.name_ja, coalesce(f.name_en, '')
		FROM ships s LEFT JOIN ships f ON f.id = s.remodel_from_id`)
	if err != nil {
		return nil, nil, fmt.Errorf("load ships: %w", err)
	}
	ids := map[string]int{}
	var refs []seasonal.ShipRef
	for rows.Next() {
		var r seasonal.ShipRef
		if err := rows.Scan(&r.NameEn, &r.ID, &r.SortNo, &r.NameJa, &r.RemodelFrom); err != nil {
			return nil, nil, err
		}
		ids[r.NameEn] = r.ID
		refs = append(refs, r)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(ids) == 0 {
		return nil, nil, errors.New("ships table is empty; run import-ships first")
	}
	return ids, refs, nil
}

func save(ctx context.Context, pool *pgxpool.Pool, graphics []seasonal.Graphic, sections []seasonal.Section, shipIDs map[string]int) error {
	var sectionsChanged, graphicsChanged int64
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		sectionIDs := map[string]int{}
		for _, s := range sections {
			tag, err := tx.Exec(ctx, `
				INSERT INTO sections (name_ja, group_ja, category, sort_order) VALUES ($1, $2, $3, $4)
				ON CONFLICT (name_ja) DO UPDATE SET
					group_ja = EXCLUDED.group_ja, category = EXCLUDED.category, sort_order = EXCLUDED.sort_order
				WHERE (sections.group_ja, sections.category, sections.sort_order)
				      IS DISTINCT FROM (EXCLUDED.group_ja, EXCLUDED.category, EXCLUDED.sort_order)`,
				s.NameJa, s.Group, s.Category, s.Order)
			if err != nil {
				return fmt.Errorf("upsert section %q: %w", s.NameJa, err)
			}
			sectionsChanged += tag.RowsAffected()
			var id int
			if err := tx.QueryRow(ctx, `SELECT id FROM sections WHERE name_ja = $1`, s.NameJa).Scan(&id); err != nil {
				return err
			}
			sectionIDs[s.NameJa] = id
		}

		for _, g := range graphics {
			var shipID *int
			var npc, damaged, page, mode, decidedBy *string
			if g.Kind == "ship" {
				id := shipIDs[g.Ship]
				shipID = &id
				decidedBy = &g.ShipBy
			} else {
				npc = &g.NPC
			}
			if g.FileDamaged != "" {
				damaged = &g.FileDamaged
			}
			if g.SeasonPage != "" {
				page = &g.SeasonPage
			}
			if g.Mode != "" {
				mode = &g.Mode
			}
			tag, err := tx.Exec(ctx, `
				INSERT INTO seasonal_graphics (kind, ship_id, npc_name, year, wiki_file_normal, wiki_file_damaged,
				                               caption, season_page, section_id, mode_ja, wiki_events, ship_decided_by, source,
				                               costume, costume_order)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
				ON CONFLICT (wiki_file_normal) DO UPDATE SET
					kind = EXCLUDED.kind, ship_id = EXCLUDED.ship_id, npc_name = EXCLUDED.npc_name,
					year = EXCLUDED.year, wiki_file_damaged = EXCLUDED.wiki_file_damaged,
					caption = EXCLUDED.caption, season_page = EXCLUDED.season_page,
					section_id = EXCLUDED.section_id, mode_ja = EXCLUDED.mode_ja,
					wiki_events = EXCLUDED.wiki_events, ship_decided_by = EXCLUDED.ship_decided_by,
					source = EXCLUDED.source, costume = EXCLUDED.costume, costume_order = EXCLUDED.costume_order
				WHERE (seasonal_graphics.kind, seasonal_graphics.ship_id, seasonal_graphics.npc_name,
				       seasonal_graphics.year, seasonal_graphics.wiki_file_damaged, seasonal_graphics.caption,
				       seasonal_graphics.season_page, seasonal_graphics.section_id, seasonal_graphics.mode_ja,
				       seasonal_graphics.wiki_events, seasonal_graphics.ship_decided_by, seasonal_graphics.source,
				       seasonal_graphics.costume, seasonal_graphics.costume_order)
				      IS DISTINCT FROM
				      (EXCLUDED.kind, EXCLUDED.ship_id, EXCLUDED.npc_name, EXCLUDED.year, EXCLUDED.wiki_file_damaged,
				       EXCLUDED.caption, EXCLUDED.season_page, EXCLUDED.section_id, EXCLUDED.mode_ja,
				       EXCLUDED.wiki_events, EXCLUDED.ship_decided_by, EXCLUDED.source,
				       EXCLUDED.costume, EXCLUDED.costume_order)`,
				g.Kind, shipID, npc, g.Year, g.FileNormal, damaged, g.Caption, page,
				sectionIDs[g.Section], mode, g.Events, decidedBy, g.Source, g.Costume, g.CostumeOrder)
			if err != nil {
				return fmt.Errorf("upsert graphic %q: %w", g.FileNormal, err)
			}
			graphicsChanged += tag.RowsAffected()
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("sections: %d inserted or updated\n", sectionsChanged)
	fmt.Printf("graphics: %d inserted or updated\n", graphicsChanged)

	// Graphics no longer on the page are reported, not deleted.
	files := make([]string, 0, len(graphics))
	for _, g := range graphics {
		files = append(files, g.FileNormal)
	}
	var stale int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM seasonal_graphics WHERE NOT (wiki_file_normal = ANY($1))`, files).Scan(&stale); err != nil {
		return err
	}
	if stale > 0 {
		fmt.Printf("warning: %d graphics in the database are no longer on the page (kept)\n", stale)
	}
	return nil
}

// writeReview lists graphics whose ship was not read from a "<ship> Full ..."
// file name, so the remodel stage can be checked by eye, and the remodel
// stages the Japanese wiki changed.
func writeReview(path string, graphics []seasonal.Graphic, stageChanged, yearChanged []string) error {
	var lines []string
	for _, c := range stageChanged {
		lines = append(lines, "stage_changed\t"+c)
	}
	for _, c := range yearChanged {
		lines = append(lines, "year_changed\t"+c)
	}
	for _, g := range graphics {
		if g.Kind == "ship" && g.ShipBy != "file" && g.ShipBy != "id" {
			lines = append(lines, strings.Join([]string{g.ShipBy, g.Ship, fmt.Sprint(g.Year), g.Caption, g.FileNormal, g.Section, g.Mode}, "\t"))
		}
		if g.ModeBy != "wikiwiki" {
			name := g.Ship
			if g.Kind == "npc" {
				name = g.NPC
			}
			lines = append(lines, strings.Join([]string{"mode_" + g.ModeBy, name, fmt.Sprint(g.Year), g.Caption, g.FileNormal, g.Section, g.Mode}, "\t"))
		}
	}
	sort.Strings(lines)
	body := "decided_by\tship\tyear\tcaption\tfile\tsection\tmode\n" + strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return err
	}
	fmt.Printf("review list: %d graphics -> %s\n", len(lines), path)
	return nil
}

// writeUnused lists the Japanese wiki entries that no graphic matched.
func writeUnused(path string, entries []wikiwiki.Entry) error {
	var b strings.Builder
	b.WriteString("section\tyear\tname\tmode\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "%s\t%d\t%s\t%s\n", e.Section, e.Year, e.Name, e.Mode)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("Japanese wiki entries without an image: %d -> %s\n", len(entries), path)
	return nil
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
