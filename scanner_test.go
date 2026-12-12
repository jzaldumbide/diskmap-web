package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClassifyFile(t *testing.T) {
	cases := map[string]string{
		"movie.mkv":   "video",
		"IMG_001.HEIC": "images",
		"song.flac":   "audio",
		"report.pdf":  "documents",
		"nas.qpkg":    "archives",
		"vm.qcow2":    "backups",
		"main.go":     "code",
		"random.xyz":  "other",
	}
	for name, want := range cases {
		if got := classifyFile(name); got != want {
			t.Fatalf("classifyFile(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestScannerEndToEnd(t *testing.T) {
	tmp := t.TempDir()
	vidDir := filepath.Join(tmp, "Videos")
	docDir := filepath.Join(tmp, "Docs")
	hidDir := filepath.Join(tmp, ".swap")
	if err := os.MkdirAll(vidDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(hidDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vidDir, "clip.mp4"), make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docDir, "notes.pdf"), make([]byte, 1024), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hidDir, "qnap_swap"), make([]byte, 8192), 0o644); err != nil {
		t.Fatal(err)
	}

	cacheDir := t.TempDir()
	sc := NewScanner(cacheDir)
	if err := sc.Start(tmp, true, true); err != nil {
		t.Fatalf("Start: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := sc.Status()
		if !st.Running && st.HasSnapshot {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	snap := sc.GetSnapshot()
	if snap == nil || snap.Tree == nil {
		t.Fatal("expected snapshot after scan")
	}
	if snap.TotalBytes != 5120 {
		t.Fatalf("TotalBytes = %d, want 5120", snap.TotalBytes)
	}
	if snap.Tree.CatStats["video"].Size != 4096 {
		t.Fatalf("video size = %d, want 4096", snap.Tree.CatStats["video"].Size)
	}
	if snap.Tree.CatStats["documents"].Size != 1024 {
		t.Fatalf("documents size = %d, want 1024", snap.Tree.CatStats["documents"].Size)
	}

	top := collectTopFiles(snap.Tree, "all", true, 10)
	if len(top) != 2 || top[0].Name != "clip.mp4" {
		t.Fatalf("unexpected top files: %+v", top)
	}
}
