// Command import-ships upserts the ship master into the ships table.
// Running it again with the same files changes nothing.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"

	"kc-seasonal/internal/db"
	"kc-seasonal/internal/source"
)

func main() {
	shipJSON := flag.String("ships", "data/sources/ship.json", "kcwiki wiki/ship.json")
	start2 := flag.String("start2", "data/sources/start2.json", "api_start2 JSON")
	flag.Parse()

	ships, err := source.LoadShips(*shipJSON, *start2)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	var changed int64
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// remodel_from_id is checked at commit, so the order of rows does not matter.
		for _, s := range ships {
			var remodelFrom *int
			if s.RemodelFromID != 0 {
				id := s.RemodelFromID
				remodelFrom = &id
			}
			tag, err := tx.Exec(ctx, `
				INSERT INTO ships (id, name_ja, name_en, reading, ship_type_id, ship_type_name, remodel_from_id, sort_no)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				ON CONFLICT (id) DO UPDATE SET
					name_ja = EXCLUDED.name_ja,
					name_en = EXCLUDED.name_en,
					reading = EXCLUDED.reading,
					ship_type_id = EXCLUDED.ship_type_id,
					ship_type_name = EXCLUDED.ship_type_name,
					remodel_from_id = EXCLUDED.remodel_from_id,
					sort_no = EXCLUDED.sort_no
				WHERE (ships.name_ja, ships.name_en, ships.reading, ships.ship_type_id,
				       ships.ship_type_name, ships.remodel_from_id, ships.sort_no)
				      IS DISTINCT FROM
				      (EXCLUDED.name_ja, EXCLUDED.name_en, EXCLUDED.reading, EXCLUDED.ship_type_id,
				       EXCLUDED.ship_type_name, EXCLUDED.remodel_from_id, EXCLUDED.sort_no)`,
				s.ID, s.NameJa, s.NameEn, s.Reading, s.ShipTypeID, s.ShipTypeName, remodelFrom, s.SortNo)
			if err != nil {
				return fmt.Errorf("upsert ship %d (%s): %w", s.ID, s.NameEn, err)
			}
			changed += tag.RowsAffected()
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ships: %d read, %d inserted or updated\n", len(ships), changed)
}
