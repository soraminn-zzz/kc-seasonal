// Command migrate applies the SQL files in db/migrations.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"kc-seasonal/internal/db"
)

func main() {
	dir := flag.String("dir", "db/migrations", "directory of *.sql migration files")
	flag.Parse()

	ctx := context.Background()
	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	applied, err := db.Migrate(ctx, pool, *dir)
	for _, name := range applied {
		fmt.Println("applied", name)
	}
	if err != nil {
		log.Fatal(err)
	}
	if len(applied) == 0 {
		fmt.Println("nothing to apply")
	}
}
