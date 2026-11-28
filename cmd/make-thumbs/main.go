// Command make-thumbs makes WebP thumbnails of the full-size images with
// cwebp and records them in graphic_images (size 'thumb'). Run fetch-images
// first. A thumbnail is made again only when it is missing or its full-size
// image changed (the full image's sha1 is kept in source_url).
package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/image/webp"

	"kc-seasonal/internal/db"
)

type job struct {
	graphicID int
	variant   string
	fullKey   string
	fullSHA1  string
	height    int
}

func main() {
	dir := flag.String("dir", "data/images", "image directory (full/ is read, thumb/ is written)")
	height := flag.Int("height", 480, "thumbnail height in pixels (smaller images are not enlarged)")
	quality := flag.Int("q", 80, "cwebp quality")
	workers := flag.Int("workers", 4, "cwebp processes at a time")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, `
		SELECT f.graphic_id, f.variant, f.storage_key, f.sha1, f.height, coalesce(t.source_url, ''), coalesce(t.storage_key, '')
		FROM graphic_images f
		LEFT JOIN graphic_images t ON t.graphic_id = f.graphic_id AND t.variant = f.variant AND t.size = 'thumb'
		WHERE f.size = 'full'
		ORDER BY f.graphic_id, f.variant`)
	if err != nil {
		log.Fatal(err)
	}
	var jobs []job
	total := 0
	for rows.Next() {
		var j job
		var thumbSource, thumbKey string
		if err := rows.Scan(&j.graphicID, &j.variant, &j.fullKey, &j.fullSHA1, &j.height, &thumbSource, &thumbKey); err != nil {
			log.Fatal(err)
		}
		total++
		if thumbSource == sourceOf(j) && thumbKey != "" {
			if _, err := os.Stat(filepath.Join(*dir, thumbKey)); err == nil {
				continue
			}
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("thumbnails: %d images, %d to make\n", total, len(jobs))

	ch := make(chan job)
	var mu sync.Mutex
	var made, failed int
	var wg sync.WaitGroup
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				err := makeThumb(ctx, pool, *dir, j, *height, *quality)
				mu.Lock()
				if err != nil {
					failed++
					fmt.Printf("failed: %s: %v\n", j.fullKey, err)
				} else {
					made++
					if made%200 == 0 {
						fmt.Printf("%d/%d done\n", made, len(jobs))
					}
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range jobs {
		if ctx.Err() != nil {
			break
		}
		ch <- j
	}
	close(ch)
	wg.Wait()
	fmt.Printf("made %d, failed %d\n", made, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

// sourceOf names the full image a thumbnail was made from, with its sha1,
// so a changed full image makes the thumbnail be made again.
func sourceOf(j job) string {
	return "thumb-of:" + j.fullKey + "#" + j.fullSHA1
}

func makeThumb(ctx context.Context, pool *pgxpool.Pool, dir string, j job, height, quality int) error {
	src := filepath.Join(dir, j.fullKey)
	key := fmt.Sprintf("thumb/%d-%s.webp", j.graphicID, j.variant)
	dst := filepath.Join(dir, key)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	args := []string{"-quiet", "-q", strconv.Itoa(quality), "-alpha_q", "90", "-m", "6", "-mt"}
	if j.height > height {
		args = append(args, "-resize", "0", strconv.Itoa(height))
	}
	args = append(args, src, "-o", tmp)
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "cwebp", args...)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("cwebp: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	body, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("read thumbnail size: %w", err)
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	sum := sha1.Sum(body)
	_, err = pool.Exec(ctx, `
		INSERT INTO graphic_images (graphic_id, variant, size, source_url, storage_key, width, height, sha1)
		VALUES ($1, $2, 'thumb', $3, $4, $5, $6, $7)
		ON CONFLICT (graphic_id, variant, size) DO UPDATE SET
			source_url = EXCLUDED.source_url, storage_key = EXCLUDED.storage_key,
			width = EXCLUDED.width, height = EXCLUDED.height, sha1 = EXCLUDED.sha1, fetched_at = now()`,
		j.graphicID, j.variant, sourceOf(j), key, cfg.Width, cfg.Height, hex.EncodeToString(sum[:]))
	if err != nil {
		return fmt.Errorf("record thumbnail: %w", err)
	}
	return nil
}
