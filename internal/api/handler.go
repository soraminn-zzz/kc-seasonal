package api

import (
	"compress/gzip"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Loader loads the data to serve (Store in production, a fake in tests).
type Loader interface {
	Load(ctx context.Context) (*Data, error)
}

// Handler returns the API routes. Images are served from imageDir under
// /images/ when imageDir is not empty (development; in production they
// come from object storage).
func Handler(l Loader, imageDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/graphics", func(w http.ResponseWriter, r *http.Request) {
		f, err := ParseFilter(r.URL.Query())
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		d, ok := load(w, r, l)
		if !ok {
			return
		}
		list := f.Apply(d.Graphics, baseFunc(d))
		writeJSON(w, r, map[string]any{"count": len(list), "graphics": list})
	})
	mux.HandleFunc("GET /api/graphics/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}
		d, ok := load(w, r, l)
		if !ok {
			return
		}
		for _, g := range d.Graphics {
			if g.ID != id {
				continue
			}
			detail := *g
			detail.Related = []int{}
			if g.Ship != nil {
				for _, o := range d.Graphics {
					if o.ID != g.ID && o.Ship != nil && o.Ship.BaseID == g.Ship.BaseID {
						detail.Related = append(detail.Related, o.ID)
					}
				}
			}
			writeJSON(w, r, detail)
			return
		}
		writeError(w, http.StatusNotFound, "graphic not found")
	})
	mux.HandleFunc("GET /api/ships", func(w http.ResponseWriter, r *http.Request) {
		d, ok := load(w, r, l)
		if !ok {
			return
		}
		// Only ships that have seasonal graphics, or whose line has some.
		lines := map[int]bool{}
		for _, sh := range d.Ships {
			if sh.GraphicCount > 0 {
				lines[sh.BaseID] = true
			}
		}
		out := []*Ship{}
		for _, sh := range d.Ships {
			if lines[sh.BaseID] {
				out = append(out, sh)
			}
		}
		writeJSON(w, r, map[string]any{"count": len(out), "ships": out})
	})
	mux.HandleFunc("GET /api/sections", func(w http.ResponseWriter, r *http.Request) {
		d, ok := load(w, r, l)
		if !ok {
			return
		}
		writeJSON(w, r, map[string]any{"count": len(d.Sections), "sections": d.Sections})
	})
	mux.HandleFunc("GET /api/costumes", func(w http.ResponseWriter, r *http.Request) {
		d, ok := load(w, r, l)
		if !ok {
			return
		}
		writeJSON(w, r, map[string]any{"count": len(d.Costumes), "costumes": d.Costumes})
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	if imageDir != "" {
		files := http.StripPrefix("/images/", http.FileServer(noDirs{http.Dir(imageDir)}))
		mux.Handle("GET /images/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=86400")
			files.ServeHTTP(w, r)
		}))
	}
	return mux
}

func load(w http.ResponseWriter, r *http.Request, l Loader) (*Data, bool) {
	d, err := l.Load(r.Context())
	if err != nil {
		log.Printf("load data: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return nil, false
	}
	return d, true
}

func baseFunc(d *Data) func(int) int {
	bases := make(map[int]int, len(d.Ships))
	for _, sh := range d.Ships {
		bases[sh.ID] = sh.BaseID
	}
	return func(id int) int { return bases[id] }
}

// writeJSON sends v with an ETag made from the body, and answers 304 when
// the client already has it.
func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("encode json: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	sum := sha1.Sum(body)
	tag := hex.EncodeToString(sum[:])
	gz := len(body) >= gzipMinSize && acceptsGzip(r.Header.Get("Accept-Encoding"))
	etag := `"` + tag + `"`
	if gz {
		etag = `"` + tag + `-gzip"` // a different representation needs its own ETag
	}
	h := w.Header()
	h.Set("ETag", etag)
	// Revalidate every time: the data changes when the import runs, and an
	// unchanged response is a cheap 304 thanks to the ETag.
	h.Set("Cache-Control", "public, no-cache")
	h.Set("Vary", "Accept-Encoding")
	if match := r.Header.Get("If-None-Match"); match != "" && etagMatches(match, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	if !gz {
		_, _ = w.Write(body)
		return
	}
	h.Set("Content-Encoding", "gzip")
	zw := gzip.NewWriter(w)
	_, _ = zw.Write(body)
	_ = zw.Close()
}

// gzipMinSize is the smallest body that is compressed.
var gzipMinSize = 1024

func acceptsGzip(header string) bool {
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.TrimSpace(name) == "gzip" && strings.ReplaceAll(params, " ", "") != "q=0" {
			return true
		}
	}
	return false
}

func etagMatches(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimSpace(t)
		if t == "*" || strings.TrimPrefix(t, "W/") == etag {
			return true
		}
	}
	return false
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// noDirs hides directory listings.
type noDirs struct{ fs http.FileSystem }

func (n noDirs) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err == nil && st.IsDir() {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}
