package api

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Data is everything the API serves. The data only changes when the
// import commands run, so it is small enough to load per request.
type Data struct {
	Ships    []*Ship
	Sections []*Section
	Costumes []*Costume
	Graphics []*Graphic
}

// Store loads the data from PostgreSQL.
type Store struct {
	Pool *pgxpool.Pool
	// ImageBaseURL is put before each image's storage key, e.g. "/images".
	ImageBaseURL string
}

// Load reads ships, sections, graphics and their images.
func (s *Store) Load(ctx context.Context) (*Data, error) {
	d := &Data{}
	ships := map[int]*Ship{}

	rows, err := s.Pool.Query(ctx, `
		SELECT id, name_ja, name_en, ship_type_id, ship_type_name, sort_no, coalesce(remodel_from_id, 0)
		FROM ships`)
	if err != nil {
		return nil, fmt.Errorf("load ships: %w", err)
	}
	for rows.Next() {
		sh := &Ship{}
		if err := rows.Scan(&sh.ID, &sh.NameJa, &sh.NameEn, &sh.ShipTypeID, &sh.ShipTypeName, &sh.SortNo, &sh.remodelFrom); err != nil {
			return nil, err
		}
		ships[sh.ID] = sh
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, sh := range ships {
		sh.BaseID = baseOf(ships, sh.ID)
	}

	sections := map[int]*Section{}
	rows, err = s.Pool.Query(ctx, `SELECT id, name_ja, group_ja, category, sort_order FROM sections`)
	if err != nil {
		return nil, fmt.Errorf("load sections: %w", err)
	}
	for rows.Next() {
		sec := &Section{}
		if err := rows.Scan(&sec.ID, &sec.NameJa, &sec.GroupJa, &sec.Category, &sec.SortOrder); err != nil {
			return nil, err
		}
		sections[sec.ID] = sec
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	graphics := map[int]*Graphic{}
	rows, err = s.Pool.Query(ctx, `
		SELECT id, kind, coalesce(ship_id, 0), coalesce(npc_name, ''), year, section_id, coalesce(mode_ja, ''),
		       costume, costume_order, coalesce(same_image_as, 0)
		FROM seasonal_graphics`)
	if err != nil {
		return nil, fmt.Errorf("load graphics: %w", err)
	}
	for rows.Next() {
		g := &Graphic{}
		var shipID int
		if err := rows.Scan(&g.ID, &g.Kind, &shipID, &g.NPCName, &g.Year, &g.SectionID, &g.ModeJa, &g.Costume, &g.costumeOrder, &g.SameImageAs); err != nil {
			return nil, err
		}
		if shipID != 0 {
			g.Ship = ships[shipID]
		}
		g.section = sections[g.SectionID]
		graphics[g.ID] = g
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// A damaged image with the same content as the normal one (an upload
	// mistake on the wiki) is left out.
	rows, err = s.Pool.Query(ctx, `
		SELECT i.graphic_id, i.variant, i.size, i.storage_key, i.width, i.height
		FROM graphic_images i
		WHERE NOT (i.variant = 'damaged' AND EXISTS (
			SELECT 1 FROM graphic_images n, graphic_images d
			WHERE n.graphic_id = i.graphic_id AND n.variant = 'normal' AND n.size = 'full'
			  AND d.graphic_id = i.graphic_id AND d.variant = 'damaged' AND d.size = 'full'
			  AND n.sha1 = d.sha1))`)
	if err != nil {
		return nil, fmt.Errorf("load images: %w", err)
	}
	for rows.Next() {
		var gid int
		var variant, size, key string
		img := &Image{}
		if err := rows.Scan(&gid, &variant, &size, &key, &img.Width, &img.Height); err != nil {
			return nil, err
		}
		g, ok := graphics[gid]
		if !ok {
			continue
		}
		img.URL = strings.TrimSuffix(s.ImageBaseURL, "/") + "/" + key
		set := &g.Normal
		if variant == "damaged" {
			if g.Damaged == nil {
				g.Damaged = &Images{}
			}
			set = g.Damaged
		}
		if size == "thumb" {
			set.Thumb = img
		} else {
			set.Full = img
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	costumes := map[string]*Costume{}
	for _, g := range graphics {
		c, ok := costumes[g.Costume]
		if !ok {
			c = &Costume{Name: g.Costume, Order: g.costumeOrder}
			costumes[g.Costume] = c
		}
		c.GraphicCount++
		if g.Ship != nil {
			g.Ship.GraphicCount++
		}
		if g.section != nil {
			g.section.GraphicCount++
		}
		d.Graphics = append(d.Graphics, g)
	}
	for _, sh := range ships {
		d.Ships = append(d.Ships, sh)
	}
	for _, sec := range sections {
		d.Sections = append(d.Sections, sec)
	}
	for _, c := range costumes {
		d.Costumes = append(d.Costumes, c)
	}
	sortData(d)
	return d, nil
}

// baseOf follows remodel_from to the first stage. It stops on loops.
func baseOf(ships map[int]*Ship, id int) int {
	seen := map[int]bool{}
	for {
		sh, ok := ships[id]
		if !ok || sh.remodelFrom == 0 || seen[id] {
			return id
		}
		seen[id] = true
		id = sh.remodelFrom
	}
}

// sortData orders sections by page order, ships by card number, and
// graphics by year (newest first), section, ship card number and ID.
func sortData(d *Data) {
	sort.Slice(d.Sections, func(i, j int) bool { return d.Sections[i].SortOrder < d.Sections[j].SortOrder })
	sort.Slice(d.Costumes, func(i, j int) bool { return d.Costumes[i].Order < d.Costumes[j].Order })
	sort.Slice(d.Ships, func(i, j int) bool {
		a, b := d.Ships[i], d.Ships[j]
		if a.SortNo != b.SortNo {
			return a.SortNo < b.SortNo
		}
		return a.ID < b.ID
	})
	sort.Slice(d.Graphics, func(i, j int) bool {
		a, b := d.Graphics[i], d.Graphics[j]
		if a.Year != b.Year {
			return a.Year > b.Year
		}
		if sa, sb := sectionOrder(a), sectionOrder(b); sa != sb {
			return sa < sb
		}
		if na, nb := shipSort(a), shipSort(b); na != nb {
			return na < nb
		}
		return a.ID < b.ID
	})
}

func sectionOrder(g *Graphic) int {
	if g.section == nil {
		return 0
	}
	return g.section.SortOrder
}

func shipSort(g *Graphic) int {
	if g.Ship == nil {
		return 1 << 30 // NPCs last
	}
	return g.Ship.SortNo
}
