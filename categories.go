package main

import (
	"path/filepath"
	"strings"
)

type CategoryDef struct {
	ID      string `json:"id"`
	LabelEN string `json:"label_en"`
	LabelES string `json:"label_es"`
	Color   string `json:"color"`
}

var Categories = []CategoryDef{
	{ID: "video", LabelEN: "Video", LabelES: "Video", Color: "#2563eb"},
	{ID: "images", LabelEN: "Photos & Images", LabelES: "Fotos e Imágenes", Color: "#10b981"},
	{ID: "audio", LabelEN: "Audio & Music", LabelES: "Audio y Música", Color: "#f59e0b"},
	{ID: "documents", LabelEN: "Documents", LabelES: "Documentos", Color: "#8b5cf6"},
	{ID: "archives", LabelEN: "Archives & ISOs", LabelES: "Comprimidos e ISOs", Color: "#ef4444"},
	{ID: "backups", LabelEN: "Backups, VMs & DBs", LabelES: "Backups, VMs y BD", Color: "#ec4899"},
	{ID: "code", LabelEN: "Code & Projects", LabelES: "Código y Proyectos", Color: "#06b6d4"},
	{ID: "other", LabelEN: "Other", LabelES: "Otros", Color: "#64748b"},
}

var extToCategory = map[string]string{
	// Video
	".mp4": "video", ".mkv": "video", ".mov": "video", ".avi": "video",
	".m4v": "video", ".wmv": "video", ".webm": "video", ".flv": "video",
	".mpeg": "video", ".mpg": "video", ".ts": "video", ".m2ts": "video",
	".3gp": "video", ".vob": "video", ".mts": "video",
	// Images & Photos
	".jpg": "images", ".jpeg": "images", ".png": "images", ".gif": "images",
	".webp": "images", ".heic": "images", ".heif": "images", ".bmp": "images",
	".tif": "images", ".tiff": "images", ".svg": "images", ".ico": "images",
	".raw": "images", ".cr2": "images", ".cr3": "images", ".nef": "images",
	".arw": "images", ".dng": "images", ".orf": "images", ".psd": "images",
	".ai": "images", ".avif": "images",
	// Audio
	".mp3": "audio", ".flac": "audio", ".wav": "audio", ".aac": "audio",
	".m4a": "audio", ".ogg": "audio", ".opus": "audio", ".wma": "audio",
	".aiff": "audio", ".aif": "audio", ".alac": "audio", ".mid": "audio",
	// Documents
	".pdf": "documents", ".doc": "documents", ".docx": "documents",
	".xls": "documents", ".xlsx": "documents", ".ppt": "documents", ".pptx": "documents",
	".odt": "documents", ".ods": "documents", ".odp": "documents",
	".txt": "documents", ".rtf": "documents", ".md": "documents",
	".csv": "documents", ".epub": "documents", ".mobi": "documents",
	".pages": "documents", ".numbers": "documents", ".key": "documents",
	// Archives & Disk Images
	".zip": "archives", ".rar": "archives", ".7z": "archives", ".tar": "archives",
	".gz": "archives", ".tgz": "archives", ".bz2": "archives", ".xz": "archives",
	".zst": "archives", ".iso": "archives", ".dmg": "archives", ".img": "archives",
	".pkg": "archives", ".qpkg": "archives", ".deb": "archives", ".rpm": "archives",
	".apk": "archives", ".ipa": "archives", ".exe": "archives", ".msi": "archives",
	// Backups, VMs & Databases
	".bak": "backups", ".backup": "backups", ".vmdk": "backups", ".qcow2": "backups",
	".vdi": "backups", ".vhd": "backups", ".vhdx": "backups", ".ova": "backups",
	".ovf": "backups", ".sql": "backups", ".sqlite": "backups", ".sqlite3": "backups",
	".db": "backups", ".dump": "backups", ".tib": "backups", ".sparsebundle": "backups",
	// Code & Projects
	".go": "code", ".py": "code", ".js": "code", ".jsx": "code", ".mjs": "code",
	".cjs": "code", ".ts": "code", ".tsx": "code", ".dart": "code",
	".java": "code", ".kt": "code", ".c": "code", ".cpp": "code", ".h": "code",
	".cs": "code", ".rs": "code", ".rb": "code", ".php": "code", ".swift": "code",
	".html": "code", ".htm": "code", ".css": "code", ".scss": "code",
	".json": "code", ".yaml": "code", ".yml": "code", ".toml": "code",
	".xml": "code", ".sh": "code", ".bash": "code", ".zsh": "code",
	".dockerfile": "code", ".vue": "code", ".svelte": "code", ".ipynb": "code",
}

func classifyFile(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if cat, ok := extToCategory[ext]; ok {
		return cat
	}
	return "other"
}
