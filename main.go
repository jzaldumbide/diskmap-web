package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed static/*
var staticFS embed.FS

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func main() {
	port := strings.TrimSpace(os.Getenv("DISKMAP_PORT"))
	if port == "" {
		port = "8790"
	}
	dataDir := strings.TrimSpace(os.Getenv("DISKMAP_DATA_DIR"))
	if dataDir == "" {
		if st, err := os.Stat("/data"); err == nil && st.IsDir() {
			dataDir = "/data"
		} else {
			dataDir = "./data"
		}
	}

	scanner := NewScanner(dataDir)

	mux := http.NewServeMux()

	// Embedded static files
	subStatic, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("embed static: %v", err)
	}
	fileServer := http.FileServer(http.FS(subStatic))

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			fileServer.ServeHTTP(w, r)
			return
		}
		raw, err := staticFS.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "index not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(raw)
	})

	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("GET /api/bootstrap", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"roots":      detectRoots(),
			"categories": Categories,
			"status":     scanner.Status(),
		})
	})

	mux.HandleFunc("GET /api/roots", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, detectRoots())
	})

	mux.HandleFunc("GET /api/browse", func(w http.ResponseWriter, r *http.Request) {
		dir := strings.TrimSpace(r.URL.Query().Get("path"))
		if dir == "" {
			roots := detectRoots()
			if len(roots) > 0 {
				dir = roots[0].Path
			} else {
				dir = "/"
			}
		}
		clean := filepath.Clean(dir)
		entries, err := os.ReadDir(clean)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		type dirItem struct {
			Name string `json:"name"`
			Path string `json:"path"`
		}
		dirs := make([]dirItem, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				dirs = append(dirs, dirItem{
					Name: e.Name(),
					Path: filepath.Join(clean, e.Name()),
				})
			}
		}
		sort.Slice(dirs, func(i, j int) bool {
			return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
		})
		writeJSON(w, http.StatusOK, map[string]any{
			"path":   clean,
			"parent": filepath.Dir(clean),
			"dirs":   dirs,
		})
	})

	mux.HandleFunc("POST /api/scan/start", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Path          string `json:"path"`
			ExcludeSystem *bool  `json:"exclude_system"`
			ExcludeHidden *bool  `json:"exclude_hidden"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
			return
		}
		if strings.TrimSpace(body.Path) == "" {
			roots := detectRoots()
			if len(roots) == 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no storage path provided"})
				return
			}
			body.Path = roots[0].Path
		}
		excludeSys := true
		if body.ExcludeSystem != nil {
			excludeSys = *body.ExcludeSystem
		}
		excludeHid := true
		if body.ExcludeHidden != nil {
			excludeHid = *body.ExcludeHidden
		}
		if err := scanner.Start(body.Path, excludeSys, excludeHid); err != nil {
			code := http.StatusBadRequest
			if err == os.ErrExist {
				code = http.StatusConflict
			}
			writeJSON(w, code, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, scanner.Status())
	})

	mux.HandleFunc("POST /api/scan/stop", func(w http.ResponseWriter, r *http.Request) {
		scanner.Stop()
		writeJSON(w, http.StatusOK, map[string]bool{"stopping": true})
	})

	mux.HandleFunc("GET /api/scan/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, scanner.Status())
	})

	mux.HandleFunc("GET /api/tree", func(w http.ResponseWriter, r *http.Request) {
		snap := scanner.GetSnapshot()
		if snap == nil || snap.Tree == nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"has_snapshot": false,
				"tree":         nil,
			})
			return
		}
		targetPath := r.URL.Query().Get("path")
		category := r.URL.Query().Get("category")
		excludeHidden := r.URL.Query().Get("exclude_hidden") == "true"
		maxDepth := 3
		if raw := r.URL.Query().Get("max_depth"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n >= 1 && n <= 5 {
				maxDepth = n
			}
		}

		sub, crumbs := findSubtree(snap.Tree, targetPath)
		viewTree := buildViewTree(sub, category, excludeHidden, maxDepth, 0)
		topFiles := collectTopFiles(sub, category, excludeHidden, 80)
		totDisk, usedDisk, freeDisk := statDiskUsage(snap.RootPath)

		catStats := sub.CatStats
		totalSize := sub.Size
		totalFiles := sub.FilesCount
		if excludeHidden && viewTree != nil {
			catStats = viewTree.CatStats
			totalSize = viewTree.Size
			totalFiles = viewTree.FilesCount
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"has_snapshot": true,
			"root_path":    snap.RootPath,
			"scanned_at":   snap.ScannedAt,
			"breadcrumbs":  crumbs,
			"tree":         viewTree,
			"cat_stats":    catStats,
			"total_size":   totalSize,
			"total_files":  totalFiles,
			"top_files":    topFiles,
			"disk": map[string]uint64{
				"total_bytes": totDisk,
				"used_bytes":  usedDisk,
				"free_bytes":  freeDisk,
			},
		})
	})

	mux.HandleFunc("GET /api/search", func(w http.ResponseWriter, r *http.Request) {
		snap := scanner.GetSnapshot()
		if snap == nil || snap.Tree == nil {
			writeJSON(w, http.StatusOK, map[string]any{"results": []FileEntry{}})
			return
		}
		targetPath := r.URL.Query().Get("path")
		q := r.URL.Query().Get("q")
		cat := r.URL.Query().Get("category")
		excludeHidden := r.URL.Query().Get("exclude_hidden") == "true"
		var minBytes int64
		if rawMb := r.URL.Query().Get("min_mb"); rawMb != "" {
			if mb, err := strconv.ParseFloat(rawMb, 64); err == nil && mb > 0 {
				minBytes = int64(mb * 1024 * 1024)
			}
		}
		sub, _ := findSubtree(snap.Tree, targetPath)
		results := searchFiles(sub, q, cat, excludeHidden, minBytes, 150)
		writeJSON(w, http.StatusOK, map[string]any{"results": results})
	})

	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		ch := scanner.Subscribe()
		defer scanner.Unsubscribe(ch)

		send := func(st ScanStatus) {
			b, _ := json.Marshal(st)
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}
		send(scanner.Status())

		keepalive := time.NewTicker(20 * time.Second)
		defer keepalive.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case st, ok := <-ch:
				if !ok {
					return
				}
				send(st)
			case <-keepalive.C:
				fmt.Fprint(w, ": keepalive\n\n")
				flusher.Flush()
			}
		}
	})

	addr := ":" + port
	log.Printf("DiskMap Web listening on http://0.0.0.0%s (data: %s)", addr, dataDir)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
