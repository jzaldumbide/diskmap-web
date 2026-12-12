package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type CatStat struct {
	Size  int64 `json:"size"`
	Count int64 `json:"count"`
}

type Node struct {
	Name       string             `json:"name"`
	Path       string             `json:"path"`
	IsDir      bool               `json:"is_dir"`
	Size       int64              `json:"size"`
	FilesCount int64              `json:"files_count"`
	Category   string             `json:"category,omitempty"`
	ModTime    int64              `json:"mod_time,omitempty"`
	CatStats   map[string]CatStat `json:"cat_stats,omitempty"`
	Children   []*Node            `json:"children,omitempty"`
}

type FileEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Category string `json:"category"`
	ModTime  int64  `json:"mod_time"`
}

type StorageRoot struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	TotalBytes uint64 `json:"total_bytes"`
	UsedBytes  uint64 `json:"used_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
}

type ScanStatus struct {
	Running        bool    `json:"running"`
	RootPath       string  `json:"root_path"`
	FilesScanned   int64   `json:"files_scanned"`
	DirsScanned    int64   `json:"dirs_scanned"`
	BytesScanned   int64   `json:"bytes_scanned"`
	EstimatedBytes uint64  `json:"estimated_bytes"`
	ProgressPct    float64 `json:"progress_pct"`
	ErrorsCount    int64   `json:"errors_count"`
	CurrentPath    string  `json:"current_path"`
	StartedAt      string  `json:"started_at"`
	CompletedAt    string  `json:"completed_at"`
	ElapsedSec     float64 `json:"elapsed_sec"`
	HasSnapshot    bool    `json:"has_snapshot"`
	ExcludeSystem  bool    `json:"exclude_system"`
	ExcludeHidden  bool    `json:"exclude_hidden"`
}

type ScanSnapshot struct {
	RootPath      string `json:"root_path"`
	ScannedAt     string `json:"scanned_at"`
	ExcludeSystem bool   `json:"exclude_system"`
	ExcludeHidden bool   `json:"exclude_hidden"`
	Tree          *Node  `json:"tree"`
	TotalFiles    int64  `json:"total_files"`
	TotalDirs     int64  `json:"total_dirs"`
	TotalBytes    int64  `json:"total_bytes"`
}

var qnapSystemDirs = map[string]bool{
	"@Recycle":            true,
	".@__thumb":           true,
	".@upload_cache":      true,
	".qpkg":               true,
	".system":             true,
	".streams":            true,
	".timemachine":        true,
	".Trash":              true,
	".Trashes":            true,
	".Spotlight-V100":     true,
	".fseventsd":          true,
	"lost+found":          true,
	"$RECYCLE.BIN":        true,
	"System Volume Information": true,
}

type Scanner struct {
	mu             sync.RWMutex
	snapshot       *ScanSnapshot
	running        bool
	cancel         context.CancelFunc
	rootPath       string
	excludeSystem  bool
	excludeHidden  bool
	estimatedBytes uint64
	topTotal       atomic.Int64
	topDone        atomic.Int64
	startedAt      time.Time
	completedAt    time.Time
	filesScanned   atomic.Int64
	dirsScanned    atomic.Int64
	bytesScanned   atomic.Int64
	errorsCount    atomic.Int64
	currentPath    atomic.Value // string
	cacheFile      string

	subMu sync.Mutex
	subs  map[chan ScanStatus]struct{}
}

func NewScanner(dataDir string) *Scanner {
	s := &Scanner{
		cacheFile: filepath.Join(dataDir, "scan_cache.json"),
		subs:      make(map[chan ScanStatus]struct{}),
	}
	s.currentPath.Store("")
	s.loadCache()
	return s
}

func (s *Scanner) loadCache() {
	raw, err := os.ReadFile(s.cacheFile)
	if err != nil {
		return
	}
	var snap ScanSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil || snap.Tree == nil {
		return
	}
	s.mu.Lock()
	s.snapshot = &snap
	s.rootPath = snap.RootPath
	s.excludeSystem = snap.ExcludeSystem
	s.excludeHidden = snap.ExcludeHidden
	s.filesScanned.Store(snap.TotalFiles)
	s.dirsScanned.Store(snap.TotalDirs)
	s.bytesScanned.Store(snap.TotalBytes)
	if t, err := time.Parse(time.RFC3339, snap.ScannedAt); err == nil {
		s.completedAt = t
	}
	s.mu.Unlock()
}

func (s *Scanner) saveCache(snap *ScanSnapshot) {
	if s.cacheFile == "" || snap == nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.cacheFile), 0o755)
	tmp := s.cacheFile + ".tmp"
	raw, err := json.Marshal(snap)
	if err != nil {
		return
	}
	if err := os.WriteFile(tmp, raw, 0o644); err == nil {
		_ = os.Rename(tmp, s.cacheFile)
	}
}

func (s *Scanner) Subscribe() chan ScanStatus {
	ch := make(chan ScanStatus, 16)
	s.subMu.Lock()
	s.subs[ch] = struct{}{}
	s.subMu.Unlock()
	return ch
}

func (s *Scanner) Unsubscribe(ch chan ScanStatus) {
	s.subMu.Lock()
	delete(s.subs, ch)
	s.subMu.Unlock()
	close(ch)
}

func (s *Scanner) broadcast() {
	st := s.Status()
	s.subMu.Lock()
	for ch := range s.subs {
		select {
		case ch <- st:
		default:
		}
	}
	s.subMu.Unlock()
}

func (s *Scanner) Status() ScanStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cur, _ := s.currentPath.Load().(string)
	var elapsed float64
	if s.running {
		elapsed = time.Since(s.startedAt).Seconds()
	} else if !s.startedAt.IsZero() && !s.completedAt.IsZero() {
		elapsed = s.completedAt.Sub(s.startedAt).Seconds()
	}
	scannedBytes := s.bytesScanned.Load()
	var pct float64
	if !s.running {
		if s.snapshot != nil {
			pct = 100
		}
	} else {
		var bytePct float64
		if s.estimatedBytes > 0 && scannedBytes > 0 {
			bytePct = (float64(scannedBytes) / float64(s.estimatedBytes)) * 100
			if bytePct > 99 {
				bytePct = 99
			}
		}
		var dirPct float64
		if tt := s.topTotal.Load(); tt > 0 {
			dirPct = (float64(s.topDone.Load()) / float64(tt)) * 100
			if dirPct > 99 {
				dirPct = 99
			}
		}
		if bytePct > 0 && dirPct > 0 {
			pct = bytePct*0.7 + dirPct*0.3
		} else if bytePct > 0 {
			pct = bytePct
		} else {
			pct = dirPct
		}
		if pct > 99 {
			pct = 99
		}
	}

	st := ScanStatus{
		Running:        s.running,
		RootPath:       s.rootPath,
		FilesScanned:   s.filesScanned.Load(),
		DirsScanned:    s.dirsScanned.Load(),
		BytesScanned:   scannedBytes,
		EstimatedBytes: s.estimatedBytes,
		ProgressPct:    pct,
		ErrorsCount:    s.errorsCount.Load(),
		CurrentPath:    cur,
		ElapsedSec:     elapsed,
		HasSnapshot:    s.snapshot != nil,
		ExcludeSystem:  s.excludeSystem,
		ExcludeHidden:  s.excludeHidden,
	}
	if !s.startedAt.IsZero() {
		st.StartedAt = s.startedAt.UTC().Format(time.RFC3339)
	}
	if !s.completedAt.IsZero() {
		st.CompletedAt = s.completedAt.UTC().Format(time.RFC3339)
	}
	return st
}

func isHiddenName(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "@")
}

func isLikelyVolumeRoot(p string) bool {
	if p == "/storage" || p == "/share" {
		return true
	}
	dir := filepath.Dir(p)
	base := filepath.Base(p)
	return dir == "/share" && (strings.HasPrefix(base, "CACHEDEV") || strings.HasPrefix(base, "MD") || strings.HasPrefix(base, "ZFS"))
}

func (s *Scanner) Start(rootPath string, excludeSystem bool, excludeHidden bool) error {
	cleanPath := filepath.Clean(rootPath)
	info, err := os.Stat(cleanPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return os.ErrInvalid
	}

	var estBytes uint64
	s.mu.RLock()
	if s.snapshot != nil && s.snapshot.RootPath == cleanPath && s.snapshot.TotalBytes > 0 {
		estBytes = uint64(s.snapshot.TotalBytes)
	}
	s.mu.RUnlock()
	if estBytes == 0 && isLikelyVolumeRoot(cleanPath) {
		_, used, _ := statDiskUsage(cleanPath)
		estBytes = used
	}

	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return os.ErrExist
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.running = true
	s.cancel = cancel
	s.rootPath = cleanPath
	s.excludeSystem = excludeSystem
	s.excludeHidden = excludeHidden
	s.estimatedBytes = estBytes
	s.topTotal.Store(0)
	s.topDone.Store(0)
	s.startedAt = time.Now()
	s.completedAt = time.Time{}
	s.filesScanned.Store(0)
	s.dirsScanned.Store(0)
	s.bytesScanned.Store(0)
	s.errorsCount.Store(0)
	s.currentPath.Store(cleanPath)
	s.mu.Unlock()

	s.broadcast()

	go s.runScan(ctx, cleanPath, excludeSystem, excludeHidden)
	return nil
}

func (s *Scanner) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *Scanner) runScan(ctx context.Context, rootPath string, excludeSystem bool, excludeHidden bool) {
	ticker := time.NewTicker(350 * time.Millisecond)
	doneTick := make(chan struct{})
	go func() {
		for {
			select {
			case <-ticker.C:
				s.broadcast()
			case <-doneTick:
				ticker.Stop()
				return
			}
		}
	}()

	workers := runtime.NumCPU() * 2
	if workers < 4 {
		workers = 4
	}
	if workers > 16 {
		workers = 16
	}
	sem := make(chan struct{}, workers)

	rootName := filepath.Base(rootPath)
	if rootName == "/" || rootName == "." || rootName == "" {
		rootName = rootPath
	}

	rootNode := s.scanDir(ctx, rootPath, rootName, excludeSystem, excludeHidden, sem, 0)
	aggregateNode(rootNode)

	close(doneTick)

	now := time.Now()
	snap := &ScanSnapshot{
		RootPath:      rootPath,
		ScannedAt:     now.UTC().Format(time.RFC3339),
		ExcludeSystem: excludeSystem,
		ExcludeHidden: excludeHidden,
		Tree:          rootNode,
		TotalFiles:    s.filesScanned.Load(),
		TotalDirs:     s.dirsScanned.Load(),
		TotalBytes:    rootNode.Size,
	}

	s.mu.Lock()
	s.running = false
	s.cancel = nil
	s.completedAt = now
	if ctx.Err() == nil || rootNode.FilesCount > 0 {
		s.snapshot = snap
	}
	s.mu.Unlock()

	if ctx.Err() == nil {
		go s.saveCache(snap)
	}
	s.broadcast()
}

func (s *Scanner) scanDir(
	ctx context.Context,
	dirPath string,
	name string,
	excludeSystem bool,
	excludeHidden bool,
	sem chan struct{},
	depth int,
) *Node {
	node := &Node{
		Name:  name,
		Path:  dirPath,
		IsDir: true,
	}
	if ctx.Err() != nil {
		return node
	}

	s.dirsScanned.Add(1)
	if depth <= 3 {
		s.currentPath.Store(dirPath)
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		s.errorsCount.Add(1)
		return node
	}

	if depth == 0 {
		var topDirs int64
		for _, e := range entries {
			if e.IsDir() && e.Type()&os.ModeSymlink == 0 {
				en := e.Name()
				if excludeSystem && qnapSystemDirs[en] {
					continue
				}
				if excludeHidden && isHiddenName(en) {
					continue
				}
				topDirs++
			}
		}
		s.topTotal.Store(topDirs)
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		children = make([]*Node, 0, len(entries))
	)

	for _, entry := range entries {
		if ctx.Err() != nil {
			break
		}
		enName := entry.Name()
		if excludeSystem && qnapSystemDirs[enName] {
			continue
		}
		if excludeHidden && isHiddenName(enName) {
			continue
		}
		// Skip symlinks to prevent loops & double-counting mounts
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		fullPath := filepath.Join(dirPath, enName)

		if entry.IsDir() {
			// Parallelize shallow/medium levels without deadlocking the semaphore
			if depth < 3 {
				select {
				case sem <- struct{}{}:
					wg.Add(1)
					go func(p, n string) {
						defer wg.Done()
						defer func() { <-sem }()
						child := s.scanDir(ctx, p, n, excludeSystem, excludeHidden, sem, depth+1)
						if depth == 0 {
							s.topDone.Add(1)
						}
						mu.Lock()
						children = append(children, child)
						mu.Unlock()
					}(fullPath, enName)
					continue
				default:
				}
			}
			child := s.scanDir(ctx, fullPath, enName, excludeSystem, excludeHidden, sem, depth+1)
			if depth == 0 {
				s.topDone.Add(1)
			}
			mu.Lock()
			children = append(children, child)
			mu.Unlock()
			continue
		}

		info, err := entry.Info()
		if err != nil {
			s.errorsCount.Add(1)
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		sz := info.Size()
		if sz < 0 {
			sz = 0
		}
		cat := classifyFile(enName)
		s.filesScanned.Add(1)
		s.bytesScanned.Add(sz)
		fileNode := &Node{
			Name:       enName,
			Path:       fullPath,
			IsDir:      false,
			Size:       sz,
			FilesCount: 1,
			Category:   cat,
			ModTime:    info.ModTime().Unix(),
		}
		mu.Lock()
		children = append(children, fileNode)
		mu.Unlock()
	}

	wg.Wait()
	node.Children = children
	return node
}

func aggregateNode(n *Node) {
	if !n.IsDir {
		return
	}
	stats := make(map[string]CatStat, len(Categories))
	var totalSize int64
	var totalFiles int64
	for _, c := range n.Children {
		if c.IsDir {
			aggregateNode(c)
			totalSize += c.Size
			totalFiles += c.FilesCount
			for k, v := range c.CatStats {
				cur := stats[k]
				cur.Size += v.Size
				cur.Count += v.Count
				stats[k] = cur
			}
		} else {
			totalSize += c.Size
			totalFiles++
			cur := stats[c.Category]
			cur.Size += c.Size
			cur.Count++
			stats[c.Category] = cur
		}
	}
	sort.Slice(n.Children, func(i, j int) bool {
		return n.Children[i].Size > n.Children[j].Size
	})
	n.Size = totalSize
	n.FilesCount = totalFiles
	n.CatStats = stats
}

func (s *Scanner) GetSnapshot() *ScanSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshot
}

func findSubtree(root *Node, targetPath string) (*Node, []map[string]string) {
	if root == nil {
		return nil, nil
	}
	cleanTarget := filepath.Clean(targetPath)
	if cleanTarget == "" || cleanTarget == "." || cleanTarget == root.Path {
		return root, []map[string]string{{"name": root.Name, "path": root.Path}}
	}
	crumbs := []map[string]string{{"name": root.Name, "path": root.Path}}
	cur := root
	rel, err := filepath.Rel(root.Path, cleanTarget)
	if err != nil || strings.HasPrefix(rel, "..") {
		return root, crumbs
	}
	parts := strings.Split(rel, string(filepath.Separator))
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		var next *Node
		for _, c := range cur.Children {
			if c.IsDir && c.Name == part {
				next = c
				break
			}
		}
		if next == nil {
			break
		}
		cur = next
		crumbs = append(crumbs, map[string]string{"name": cur.Name, "path": cur.Path})
	}
	return cur, crumbs
}

// buildViewTree produces a pruned tree tailored for fast interactive Canvas treemap rendering.
func buildViewTree(n *Node, category string, excludeHidden bool, maxDepth int, depth int) *Node {
	if n == nil {
		return nil
	}
	if depth > 0 && excludeHidden && isHiddenName(n.Name) {
		return nil
	}
	if !n.IsDir {
		if category != "" && category != "all" && n.Category != category {
			return nil
		}
		copyNode := *n
		return &copyNode
	}

	// Recompute effective size/stats when excludeHidden filters out children dynamically
	if excludeHidden {
		out := &Node{
			Name:     n.Name,
			Path:     n.Path,
			IsDir:    true,
			CatStats: make(map[string]CatStat, len(Categories)),
		}
		var kept []*Node
		var totalSize int64
		var totalFiles int64
		limit := 140
		if depth >= 2 {
			limit = 48
		}
		var groupedSize int64
		var groupedCount int64
		for _, child := range n.Children {
			if isHiddenName(child.Name) {
				continue
			}
			sub := buildViewTree(child, category, true, maxDepth, depth+1)
			if sub == nil || sub.Size <= 0 {
				continue
			}
			totalSize += sub.Size
			totalFiles += sub.FilesCount
			if sub.IsDir {
				for k, v := range sub.CatStats {
					cur := out.CatStats[k]
					cur.Size += v.Size
					cur.Count += v.Count
					out.CatStats[k] = cur
				}
			} else {
				cur := out.CatStats[sub.Category]
				cur.Size += sub.Size
				cur.Count += sub.FilesCount
				out.CatStats[sub.Category] = cur
			}
			if depth < maxDepth {
				if len(kept) < limit {
					kept = append(kept, sub)
				} else {
					groupedSize += sub.Size
					groupedCount += sub.FilesCount
				}
			}
		}
		if depth < maxDepth && groupedSize > 0 {
			cat := "other"
			if category != "" && category != "all" {
				cat = category
			}
			kept = append(kept, &Node{
				Name:       "… (" + itoa64(groupedCount) + " smaller items)",
				Path:       n.Path,
				IsDir:      false,
				Size:       groupedSize,
				FilesCount: groupedCount,
				Category:   cat,
			})
		}
		sort.Slice(kept, func(i, j int) bool { return kept[i].Size > kept[j].Size })
		out.Size = totalSize
		out.FilesCount = totalFiles
		if depth < maxDepth {
			out.Children = kept
		}
		if depth > 0 && out.Size <= 0 {
			return nil
		}
		return out
	}

	var dirSize int64
	var dirFiles int64
	if category != "" && category != "all" {
		st := n.CatStats[category]
		dirSize = st.Size
		dirFiles = st.Count
		if dirSize == 0 && dirFiles == 0 && depth > 0 {
			return nil
		}
	} else {
		dirSize = n.Size
		dirFiles = n.FilesCount
	}

	out := &Node{
		Name:       n.Name,
		Path:       n.Path,
		IsDir:      true,
		Size:       dirSize,
		FilesCount: dirFiles,
		CatStats:   n.CatStats,
	}

	if depth >= maxDepth || len(n.Children) == 0 {
		return out
	}

	limit := 140
	if depth >= 2 {
		limit = 48
	}
	var kept []*Node
	var groupedSize int64
	var groupedCount int64

	for _, child := range n.Children {
		cSize := child.Size
		if category != "" && category != "all" {
			if child.IsDir {
				cSize = child.CatStats[category].Size
			} else if child.Category != category {
				continue
			}
		}
		if cSize <= 0 {
			continue
		}
		if len(kept) < limit {
			sub := buildViewTree(child, category, false, maxDepth, depth+1)
			if sub != nil && sub.Size > 0 {
				kept = append(kept, sub)
			}
		} else {
			groupedSize += cSize
			if child.IsDir {
				if category != "" && category != "all" {
					groupedCount += child.CatStats[category].Count
				} else {
					groupedCount += child.FilesCount
				}
			} else {
				groupedCount++
			}
		}
	}

	if groupedSize > 0 {
		cat := "other"
		if category != "" && category != "all" {
			cat = category
		}
		kept = append(kept, &Node{
			Name:       "… (" + itoa64(groupedCount) + " smaller items)",
			Path:       n.Path,
			IsDir:      false,
			Size:       groupedSize,
			FilesCount: groupedCount,
			Category:   cat,
		})
	}

	sort.Slice(kept, func(i, j int) bool {
		return kept[i].Size > kept[j].Size
	})
	out.Children = kept
	return out
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [24]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func collectTopFiles(n *Node, category string, excludeHidden bool, limit int) []FileEntry {
	files := make([]FileEntry, 0, 256)
	var walk func(cur *Node, depth int)
	walk = func(cur *Node, depth int) {
		if cur == nil {
			return
		}
		if depth > 0 && excludeHidden && isHiddenName(cur.Name) {
			return
		}
		if !cur.IsDir {
			if category == "" || category == "all" || cur.Category == category {
				files = append(files, FileEntry{
					Name:     cur.Name,
					Path:     cur.Path,
					Size:     cur.Size,
					Category: cur.Category,
					ModTime:  cur.ModTime,
				})
			}
			return
		}
		if category != "" && category != "all" && cur.CatStats[category].Count == 0 {
			return
		}
		for _, ch := range cur.Children {
			walk(ch, depth+1)
		}
	}
	walk(n, 0)
	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})
	if len(files) > limit {
		files = files[:limit]
	}
	return files
}

func searchFiles(n *Node, query string, category string, excludeHidden bool, minBytes int64, limit int) []FileEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	results := make([]FileEntry, 0, 64)
	var walk func(cur *Node, depth int)
	walk = func(cur *Node, depth int) {
		if cur == nil {
			return
		}
		if depth > 0 && excludeHidden && isHiddenName(cur.Name) {
			return
		}
		if !cur.IsDir {
			if cur.Size < minBytes {
				return
			}
			if category != "" && category != "all" && cur.Category != category {
				return
			}
			if q == "" || strings.Contains(strings.ToLower(cur.Name), q) || strings.Contains(strings.ToLower(cur.Path), q) {
				results = append(results, FileEntry{
					Name:     cur.Name,
					Path:     cur.Path,
					Size:     cur.Size,
					Category: cur.Category,
					ModTime:  cur.ModTime,
				})
			}
			return
		}
		if category != "" && category != "all" && cur.CatStats[category].Count == 0 {
			return
		}
		for _, ch := range cur.Children {
			walk(ch, depth+1)
		}
	}
	walk(n, 0)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Size > results[j].Size
	})
	if len(results) > limit {
		results = results[:limit]
	}
	return results
}

func statDiskUsage(path string) (total, used, free uint64) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, 0
	}
	bsize := uint64(st.Bsize)
	total = st.Blocks * bsize
	free = st.Bavail * bsize
	if total >= free {
		used = total - free
	}
	return total, used, free
}

func detectRoots() []StorageRoot {
	var roots []StorageRoot
	seen := map[string]bool{}

	addRoot := func(name, p string) {
		clean := filepath.Clean(p)
		if seen[clean] {
			return
		}
		info, err := os.Stat(clean)
		if err != nil || !info.IsDir() {
			return
		}
		seen[clean] = true
		tot, used, free := statDiskUsage(clean)
		roots = append(roots, StorageRoot{
			Name:       name,
			Path:       clean,
			TotalBytes: tot,
			UsedBytes:  used,
			FreeBytes:  free,
		})
	}

	if envRoots := strings.TrimSpace(os.Getenv("DISKMAP_ROOTS")); envRoots != "" {
		for _, raw := range strings.Split(envRoots, ",") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			if parts := strings.SplitN(raw, "|", 2); len(parts) == 2 {
				addRoot(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
			} else {
				addRoot(filepath.Base(raw), raw)
			}
		}
	}

	// Standard Docker mount
	addRoot("NAS Storage (/storage)", "/storage")

	// QNAP QTS dynamic storage pools (CACHEDEV*, ZFS*, MD*)
	for _, pat := range []string{"/share/CACHEDEV*_DATA", "/share/ZFS*_DATA", "/share/MD*_DATA"} {
		matches, _ := filepath.Glob(pat)
		sort.Strings(matches)
		for _, m := range matches {
			addRoot("QNAP "+filepath.Base(m), m)
		}
	}
	addRoot("QNAP Shares (/share)", "/share")

	// Fallback for local dev (macOS / Linux)
	if len(roots) == 0 {
		if home, err := os.UserHomeDir(); err == nil {
			addRoot("Home ("+filepath.Base(home)+")", home)
		}
		if cwd, err := os.Getwd(); err == nil {
			addRoot("Current Folder", cwd)
		}
	}

	return roots
}
