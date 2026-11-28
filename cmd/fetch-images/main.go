// Command fetch-images downloads the full-size images of the seasonal
// graphics from the English KanColle Wiki's image site into data/images/
// and records them in graphic_images. Run import-seasonal first.
//
// It is polite and resumable: one request at a time with a pause between
// them, a descriptive User-Agent, and images already saved with the same
// sha1 are skipped, so it can be stopped and run again.
package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kc-seasonal/internal/db"
	"kc-seasonal/internal/wiki"
)

const userAgent = "kc-seasonal/0.1 (fan site image fetcher; one request per second)"

type target struct {
	graphicID int
	variant   string // normal / damaged
	file      string
	source    string // enwiki / manual
	// storedSHA1 is the sha1 recorded for the saved image ("" if none);
	// a manual file whose content changed is copied again.
	storedSHA1 string
}

func main() {
	dir := flag.String("dir", "data/images", "where image files are saved")
	manualDir := flag.String("manual", "data/manual-images", "where the local images of source 'manual' are")
	pause := flag.Duration("pause", time.Second, "wait between requests")
	limit := flag.Int("limit", 0, "download at most this many images (0: all)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// Images not saved yet (or whose file went missing).
	rows, err := pool.Query(ctx, `
		SELECT g.id, v.variant, v.file, g.source, coalesce(i.storage_key, ''), coalesce(i.sha1, '')
		FROM seasonal_graphics g
		CROSS JOIN LATERAL (VALUES ('normal', g.wiki_file_normal), ('damaged', g.wiki_file_damaged)) AS v(variant, file)
		LEFT JOIN graphic_images i ON i.graphic_id = g.id AND i.variant = v.variant AND i.size = 'full'
		WHERE v.file IS NOT NULL
		ORDER BY g.id, v.variant DESC`)
	if err != nil {
		log.Fatal(err)
	}
	var todo []target
	total := 0
	for rows.Next() {
		var t target
		var key string
		if err := rows.Scan(&t.graphicID, &t.variant, &t.file, &t.source, &key, &t.storedSHA1); err != nil {
			log.Fatal(err)
		}
		total++
		if key != "" && t.source != "manual" {
			if _, err := os.Stat(filepath.Join(*dir, key)); err == nil {
				continue
			}
		}
		todo = append(todo, t)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	if *limit > 0 && len(todo) > *limit {
		todo = todo[:*limit]
	}
	fmt.Printf("images: %d in total, %d to check or download\n", total, len(todo))
	if len(todo) == 0 {
		return
	}

	// Local images first: no network.
	var saved, missing, failed int
	var remote []target
	for _, t := range todo {
		if t.source != "manual" {
			remote = append(remote, t)
			continue
		}
		copied, err := copyManual(ctx, pool, *dir, *manualDir, t)
		if err != nil {
			failed++
			fmt.Printf("failed: %s: %v\n", t.file, err)
			continue
		}
		if copied {
			saved++
			fmt.Printf("copied %s\n", t.file)
		}
	}
	todo = remote

	client := wiki.NewClient(userAgent)
	files := make([]string, len(todo))
	for i, t := range todo {
		files[i] = t.file
	}
	infos := map[string]wiki.ImageInfo{}
	if len(todo) > 0 {
		infos, err = client.ImageInfos(ctx, files, *pause)
		if err != nil {
			log.Fatal(err)
		}
	}

	start := time.Now()
	for i, t := range todo {
		info, ok := infos[t.file]
		if !ok {
			missing++
			fmt.Printf("missing on the wiki: %s\n", t.file)
			continue
		}
		if err := sleepCtx(ctx, *pause); err != nil {
			break
		}
		if err := fetchOne(ctx, client, pool, *dir, t, info); err != nil {
			if ctx.Err() != nil {
				break
			}
			failed++
			fmt.Printf("failed: %s: %v\n", t.file, err)
			continue
		}
		saved++
		if (i+1)%50 == 0 {
			fmt.Printf("%d/%d done (%s)\n", i+1, len(todo), time.Since(start).Round(time.Second))
		}
	}
	fmt.Printf("saved %d, missing %d, failed %d\n", saved, missing, failed)
	if ctx.Err() != nil {
		fmt.Println("stopped; run again to continue")
	}
	if missing+failed > 0 {
		os.Exit(1)
	}
}

// copyManual copies a local image ("manual/<file name>" in
// data/manual-images/) into the image directory and records it. It returns
// false when the saved copy is already the same file.
func copyManual(ctx context.Context, pool *pgxpool.Pool, dir, manualDir string, t target) (bool, error) {
	name, ok := strings.CutPrefix(t.file, "manual/")
	if !ok || name == "" || strings.ContainsAny(name, `/\`) {
		return false, fmt.Errorf("bad manual file key %q", t.file)
	}
	src := filepath.Join(manualDir, name)
	body, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	sum := sha1.Sum(body)
	sha := hex.EncodeToString(sum[:])
	if sha == t.storedSHA1 {
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("full/%d-%s%s", t.graphicID, t.variant, strings.ToLower(filepath.Ext(name))))); err == nil {
			return false, nil
		}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return false, fmt.Errorf("read image size: %w", err)
	}
	return true, store(ctx, pool, dir, t, body, filepath.Ext(name), "file:"+src, cfg.Width, cfg.Height, sha)
}

// fetchOne downloads one image, checks its sha1 against the wiki's,
// writes it to dir/full/<graphic id>-<variant>.<ext> and records it.
func fetchOne(ctx context.Context, client *wiki.Client, pool *pgxpool.Pool, dir string, t target, info wiki.ImageInfo) error {
	body, err := client.Download(ctx, info.URL)
	if err != nil {
		return err
	}
	sum := sha1.Sum(body)
	got := hex.EncodeToString(sum[:])
	if got != info.SHA1 {
		return fmt.Errorf("sha1 mismatch: got %s, wiki says %s", got, info.SHA1)
	}
	return store(ctx, pool, dir, t, body, filepath.Ext(info.Title), info.URL, info.Width, info.Height, info.SHA1)
}

// store writes an image to dir/full/<graphic id>-<variant><ext> and
// records it in graphic_images.
func store(ctx context.Context, pool *pgxpool.Pool, dir string, t target, body []byte, ext, sourceURL string, width, height int, sha string) error {
	ext = strings.ToLower(ext)
	if ext == "" {
		ext = ".png"
	}
	key := fmt.Sprintf("full/%d-%s%s", t.graphicID, t.variant, ext)
	path := filepath.Join(dir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Write to a temporary file first so an interrupted run leaves no broken image.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO graphic_images (graphic_id, variant, size, source_url, storage_key, width, height, sha1)
		VALUES ($1, $2, 'full', $3, $4, $5, $6, $7)
		ON CONFLICT (graphic_id, variant, size) DO UPDATE SET
			source_url = EXCLUDED.source_url, storage_key = EXCLUDED.storage_key,
			width = EXCLUDED.width, height = EXCLUDED.height, sha1 = EXCLUDED.sha1, fetched_at = now()`,
		t.graphicID, t.variant, sourceURL, key, width, height, sha)
	if err != nil {
		return fmt.Errorf("record image: %w", err)
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	tm := time.NewTimer(d)
	defer tm.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-tm.C:
		return nil
	}
}
