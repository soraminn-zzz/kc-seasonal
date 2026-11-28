// Command export writes what the API serves as static JSON files, so the
// site can be hosted without a server (Cloudflare Pages). The files are the
// same as the API responses:
//
//	<out>/data/graphics.json  = GET /api/graphics
//	<out>/data/costumes.json  = GET /api/costumes
//	<out>/data/sections.json  = GET /api/sections
//	<out>/data/ships.json     = GET /api/ships
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	"kc-seasonal/internal/api"
	"kc-seasonal/internal/db"
)

func main() {
	out := flag.String("out", "site", "output directory")
	imageBase := flag.String("image-base", "/images", "URL put before image storage keys")
	flag.Parse()

	ctx := context.Background()
	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// Use the API handler itself, so the files are exactly what it serves.
	h := api.Handler(&api.Store{Pool: pool, ImageBaseURL: *imageBase}, "")
	if err := os.MkdirAll(filepath.Join(*out, "data"), 0o755); err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"graphics", "costumes", "sections", "ships"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/"+name, nil))
		if rec.Code != http.StatusOK {
			log.Fatalf("GET /api/%s: status %d: %s", name, rec.Code, rec.Body)
		}
		var check any
		if err := json.Unmarshal(rec.Body.Bytes(), &check); err != nil {
			log.Fatalf("GET /api/%s: %v", name, err)
		}
		path := filepath.Join(*out, "data", name+".json")
		if err := os.WriteFile(path, rec.Body.Bytes(), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote %s (%d bytes)\n", path, rec.Body.Len())
	}
}
