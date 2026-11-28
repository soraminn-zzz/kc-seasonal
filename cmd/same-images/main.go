// Command same-images finds remodel stages whose seasonal graphics are the
// same picture, so the site can show them as one card. Two graphics of the
// same ship line, year, section and mode are the same picture when their
// full-size normal images have the same size and almost no pixel differs
// strongly (images taken from different sites differ slightly in colour, as
// kc-ko.com stores palette PNGs). The result is written to
// seasonal_graphics.same_image_as (the first graphic of each group, by card
// number), and NULL for graphics that are not in a group.
package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"

	"kc-seasonal/internal/db"
)

type graphic struct {
	id, sortNo int
	key        string // ship line, year, section, mode
	file       string // full-size normal image
	name       string
}

func main() {
	dir := flag.String("dir", "data/images", "image directory")
	strong := flag.Int("strong", 48, "a pixel differs strongly when a channel differs by more than this")
	maxShare := flag.Float64("max-share", 0.0002, "same picture when at most this share of pixels differ strongly")
	dryRun := flag.Bool("dry-run", false, "print the groups without writing")
	flag.Parse()

	ctx := context.Background()
	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, `
		WITH RECURSIVE line(id, root) AS (
			SELECT id, id FROM ships WHERE remodel_from_id IS NULL
			UNION ALL SELECT s.id, l.root FROM ships s JOIN line l ON s.remodel_from_id = l.id
		)
		SELECT g.id, s.sort_no, concat_ws('|', l.root, g.year, g.section_id, g.mode_ja), i.storage_key, s.name_ja
		FROM seasonal_graphics g
		JOIN ships s ON s.id = g.ship_id
		JOIN line l ON l.id = g.ship_id
		JOIN graphic_images i ON i.graphic_id = g.id AND i.variant = 'normal' AND i.size = 'full'`)
	if err != nil {
		log.Fatal(err)
	}
	byKey := map[string][]graphic{}
	for rows.Next() {
		var g graphic
		if err := rows.Scan(&g.id, &g.sortNo, &g.key, &g.file, &g.name); err != nil {
			log.Fatal(err)
		}
		byKey[g.key] = append(byKey[g.key], g)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	sameAs := map[int]int{}
	pairs, same := 0, 0
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		gs := byKey[k]
		if len(gs) < 2 {
			continue
		}
		sort.Slice(gs, func(i, j int) bool {
			if gs[i].sortNo != gs[j].sortNo {
				return gs[i].sortNo < gs[j].sortNo
			}
			return gs[i].id < gs[j].id
		})
		imgs := make([]*image.RGBA, len(gs))
		for i, g := range gs {
			imgs[i], err = load(filepath.Join(*dir, g.file))
			if err != nil {
				log.Fatal(err)
			}
		}
		// Each graphic joins the group of the first earlier graphic it matches.
		lead := make([]int, len(gs))
		for i := range gs {
			lead[i] = i
			for j := 0; j < i; j++ {
				pairs++
				share, ok := strongShare(imgs[i], imgs[j], *strong)
				if ok && share <= *maxShare {
					same++
					lead[i] = lead[j]
					fmt.Printf("same  %-14s %-14s %s (strong diff %.4f%%)\n", gs[j].name, gs[i].name, k, share*100)
					break
				}
				if ok {
					fmt.Printf("diff  %-14s %-14s %s (strong diff %.4f%%)\n", gs[j].name, gs[i].name, k, share*100)
				} else {
					fmt.Printf("diff  %-14s %-14s %s (size differs)\n", gs[j].name, gs[i].name, k)
				}
			}
		}
		for i, l := range lead {
			if l != i {
				sameAs[gs[i].id] = gs[l].id
				sameAs[gs[l].id] = gs[l].id
			}
		}
	}
	fmt.Printf("compared %d pairs, %d same; %d graphics in groups\n", pairs, same, len(sameAs))
	if *dryRun {
		return
	}
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE seasonal_graphics SET same_image_as = NULL WHERE same_image_as IS NOT NULL`); err != nil {
			return err
		}
		for id, lead := range sameAs {
			if _, err := tx.Exec(ctx, `UPDATE seasonal_graphics SET same_image_as = $1 WHERE id = $2`, lead, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}

func load(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
	return dst, nil
}

// strongShare returns the share of pixels where a colour channel (weighted
// by alpha) differs by more than limit; ok is false when the sizes differ.
func strongShare(a, b *image.RGBA, limit int) (float64, bool) {
	if a.Bounds().Dx() != b.Bounds().Dx() || a.Bounds().Dy() != b.Bounds().Dy() {
		return 0, false
	}
	n, strong := 0, 0
	pa, pb := a.Pix, b.Pix
	for i := 0; i+3 < len(pa); i += 4 {
		aa, ab := int(pa[i+3]), int(pb[i+3])
		if aa == 0 && ab == 0 {
			continue // transparent in both
		}
		n++
		d := abs(aa - ab)
		for c := 0; c < 3; c++ {
			// Compare colours as drawn on white, so transparent pixels with
			// different hidden colours do not count.
			ca := (int(pa[i+c])*aa + 255*(255-aa)) / 255
			cb := (int(pb[i+c])*ab + 255*(255-ab)) / 255
			d = max(d, abs(ca-cb))
		}
		if d > limit {
			strong++
		}
	}
	if n == 0 {
		return 0, true
	}
	return float64(strong) / float64(n), true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
