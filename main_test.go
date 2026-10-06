package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestHumanizeBytes(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{100, "100 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
		{1099511627776, "1.0 TB"},
		{1125899906842624, "1.0 PB"},
		{1152921504606846976, "1.0 EB"},
		{5120, "5.0 KB"},
		{3145728, "3.0 MB"},
	}

	for _, tc := range tests {
		result := humanizeBytes(tc.input)
		if result != tc.expected {
			t.Errorf("humanizeBytes(%d) = %q, want %q", tc.input, result, tc.expected)
		}
	}
}

func TestModeString(t *testing.T) {
	tests := []struct {
		name     string
		mode     fs.FileMode
		expected string
	}{
		{"regular file 644", 0644, "-rw-r--r--"},
		{"regular file 755", 0755, "-rwxr-xr-x"},
		{"regular file 600", 0600, "-rw-------"},
		{"directory 755", fs.ModeDir | 0755, "drwxr-xr-x"},
		{"directory 700", fs.ModeDir | 0700, "drwx------"},
		{"symlink", fs.ModeSymlink | 0777, "lrwxrwxrwx"},
		{"socket", fs.ModeSocket | 0666, "srw-rw-rw-"},
		{"named pipe", fs.ModeNamedPipe | 0644, "prw-r--r--"},
		{"block device", fs.ModeDevice | 0660, "brw-rw----"},
		{"char device", fs.ModeCharDevice | 0660, "-rw-rw----"},
		{"setuid", 0644 | fs.ModeSetuid, "-rwSr--r--"},
		{"setuid with exec", 0755 | fs.ModeSetuid, "-rwsr-xr-x"},
		{"setgid", 0644 | fs.ModeSetgid, "-rw-r-Sr--"},
		{"setgid with exec", 0755 | fs.ModeSetgid, "-rwxr-sr-x"},
		{"sticky", 0644 | fs.ModeSticky, "-rw-r--r-T"},
		{"sticky with exec", 0755 | fs.ModeSticky, "-rwxr-xr-t"},
		{"no permissions", 0000, "----------"},
		{"all permissions", 0777, "-rwxrwxrwx"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := modeString(tc.mode)
			if result != tc.expected {
				t.Errorf("modeString(%v) = %q, want %q", tc.mode, result, tc.expected)
			}
		})
	}
}

func TestDepthIndicatorStr(t *testing.T) {
	tests := []struct {
		name     string
		depth    int
		style    string
		expected string
	}{
		{"number style depth 1", 1, "number", "[1] "},
		{"number style depth 3", 3, "number", "[3] "},
		{"bar style depth 1", 1, "bar", "▸ "},
		{"bar style depth 2", 2, "bar", "▸▸ "},
		{"bar style depth 3", 3, "bar", "▸▸▸ "},
		{"empty style", 2, "", ""},
		{"unknown style", 2, "unknown", ""},
		{"bar style depth 0", 0, "bar", " "},
		{"number style depth 0", 0, "number", "[0] "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := depthIndicatorStr(tc.depth, tc.style)
			if result != tc.expected {
				t.Errorf("depthIndicatorStr(%d, %q) = %q, want %q", tc.depth, tc.style, result, tc.expected)
			}
		})
	}
}

func TestGetIcon(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		info     fs.FileInfo
		expected string
	}{
		{"exact name match - Dockerfile", "Dockerfile", nil, "\uf308"},
		{"exact name match - go.mod", "go.mod", nil, "\ue627"},
		{"exact name match - .gitignore", ".gitignore", nil, "\uf1d3"},
		{"exact name match - README", "README", nil, "\ue609"},
		{"exact name match - LICENSE", "LICENSE", nil, "\ue60a"},
		{"exact name match - Makefile", "Makefile", nil, "\ue615"},
		{"ext match .go", "main.go", nil, "\ue627"},
		{"ext match .js", "app.js", nil, "\ue74e"},
		{"ext match .py", "script.py", nil, "\ue606"},
		{"ext match .ts", "index.ts", nil, "\ue628"},
		{"ext match .rs", "lib.rs", nil, "\ue68b"},
		{"ext match .css", "style.css", nil, "\ue749"},
		{"ext match .html", "index.html", nil, "\uf13b"},
		{"ext match .json", "config.json", nil, "\ue60b"},
		{"ext match .yaml", "config.yaml", nil, "\ue60b"},
		{"ext match .md", "notes.md", nil, "\ue609"},
		{"ext match .png", "image.png", nil, "\uf1c5"},
		{"ext match .jpg", "photo.jpg", nil, "\uf1c5"},
		{"ext match .pdf", "doc.pdf", nil, "\uf1c1"},
		{"ext match .zip", "archive.zip", nil, "\uf410"},
		{"dir fallback", "mydir", &fakeFileInfo{name: "mydir", mode: fs.ModeDir}, "\uf115"},
		{"symlink fallback", "link", &fakeFileInfo{name: "link", mode: fs.ModeSymlink}, "\uf481"},
		{"executable fallback", "script", &fakeFileInfo{name: "script", mode: 0755}, "\uf489"},
		{"default file", "unknown.xyz", &fakeFileInfo{name: "unknown.xyz", mode: 0644}, "\uf016"},
		{"nil info", "unknownfile", nil, "\uf016"},
		{"case insensitive name", "dockerfile", nil, "\uf308"},
		{"case insensitive ext", "FILE.GO", nil, "\ue627"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := GetIcon(tc.fileName, tc.info)
			if result != tc.expected {
				t.Errorf("GetIcon(%q, %v) = %q, want %q", tc.fileName, tc.info, result, tc.expected)
			}
		})
	}
}

func TestGetExtIcon(t *testing.T) {
	tests := []struct {
		name     string
		ext      string
		expected string
	}{
		{"go", "go", "\ue627"},
		{"go with dot", ".go", "\ue627"},
		{"js", "js", "\ue74e"},
		{"py", "py", "\ue606"},
		{"rs", "rs", "\ue68b"},
		{"unknown ext", "xyz", "\uf016"},
		{"empty ext", "", "\uf016"},
		{"case insensitive", "GO", "\ue627"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := GetExtIcon(tc.ext)
			if result != tc.expected {
				t.Errorf("GetExtIcon(%q) = %q, want %q", tc.ext, result, tc.expected)
			}
		})
	}
}

func TestAddColor(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		info     fs.FileInfo
		opt      options
		expected string
	}{
		{"directory", "mydir", &fakeFileInfo{name: "mydir", mode: fs.ModeDir}, options{isTerminal: true}, "\033[1;34m" + "mydir" + "\033[0m"},
		{"symlink", "link", &fakeFileInfo{name: "link", mode: fs.ModeSymlink}, options{isTerminal: true}, "\033[1;36m" + "link" + "\033[0m"},
		{"executable", "script", &fakeFileInfo{name: "script", mode: 0755}, options{isTerminal: true}, "\033[1;32m" + "script" + "\033[0m"},
		{"regular file", "file.txt", &fakeFileInfo{name: "file.txt", mode: 0644}, options{isTerminal: true}, "file.txt"},
		{"no color flag", "file.txt", &fakeFileInfo{name: "file.txt", mode: 0644}, options{isTerminal: true, noColor: true}, "file.txt"},
		{"not terminal", "file.txt", &fakeFileInfo{name: "file.txt", mode: 0644}, options{isTerminal: false}, "file.txt"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := addColor(tc.text, tc.info, tc.opt)
			if result != tc.expected {
				t.Errorf("addColor(%q, %v, %v) = %q, want %q", tc.text, tc.info, tc.opt, result, tc.expected)
			}
		})
	}
}

func TestFormatGroup(t *testing.T) {
	tests := []struct {
		name     string
		entry    printEntry
		opt      options
		expected string
	}{
		{"basic group", printEntry{isGroup: true, ext: ".go", count: 5, size: 1024}, options{}, "5 *.go files 1.0 KB"},
		{"no extension", printEntry{isGroup: true, ext: "", count: 3, size: 512}, options{}, "3 no extension files 512 B"},
		{"no size", printEntry{isGroup: true, ext: ".js", count: 2, size: 256}, options{noSize: true}, "2 *.js files"},
		{"raw bytes", printEntry{isGroup: true, ext: ".py", count: 4, size: 2048}, options{noHuman: true}, "4 *.py files 2048"},
		{"terminal colored", printEntry{isGroup: true, ext: ".rs", count: 10, size: 4096}, options{isTerminal: true}, "\033[1;33m10 *.rs files 4.0 KB\033[0m"},
		{"terminal no color", printEntry{isGroup: true, ext: ".ts", count: 6, size: 1234}, options{isTerminal: true, noColor: true}, "6 *.ts files 1.2 KB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := formatGroup(tc.entry, tc.opt)
			if result != tc.expected {
				t.Errorf("formatGroup(%v, %v) = %q, want %q", tc.entry, tc.opt, result, tc.expected)
			}
		})
	}
}

func TestMergeConfig(t *testing.T) {
	tests := []struct {
		name     string
		opt      options
		cfg      config
		expected options
	}{
		{"all from config", options{}, config{All: true}, options{all: true}},
		{"dirsOnly from config", options{}, config{DirsOnly: true}, options{dirsOnly: true}},
		{"level from config", options{level: -1}, config{Level: 3}, options{level: 3}},
		{"level cli takes precedence", options{level: 2}, config{Level: 3}, options{level: 2}},
		{"dirsFirst from config", options{}, config{DirsFirst: true}, options{dirsFirst: true}},
		{"sortRecent from config", options{}, config{SortRecent: true}, options{sortRecent: true}},
		{"fullPath from config", options{}, config{FullPath: true}, options{fullPath: true}},
		{"showPerm from config", options{}, config{ShowPerm: true}, options{showPerm: true}},
		{"noSize from config", options{}, config{NoSize: true}, options{noSize: true}},
		{"noHuman from config", options{}, config{NoHuman: true}, options{noHuman: true}},
		{"noColor from config", options{}, config{NoColor: true}, options{noColor: true}},
		{"nerdFont from config", options{}, config{NerdFont: true}, options{nerdFont: true}},
		{"groupCount from config", options{groupCount: -1}, config{GroupCount: 10}, options{groupCount: 10}},
		{"groupCount cli takes precedence", options{groupCount: 5}, config{GroupCount: 10}, options{groupCount: 5}},
		{"noReport from config", options{}, config{NoReport: true}, options{noReport: true}},
		{"noDirSize from config", options{}, config{NoDirSize: true}, options{noDirSize: true}},
		{"depthIndicator from config", options{depthIndicator: ""}, config{DepthIndicator: "number"}, options{depthIndicator: "number"}},
		{"depthIndicator cli takes precedence", options{depthIndicator: "bar"}, config{DepthIndicator: "number"}, options{depthIndicator: "bar"}},
		{"pager from config", options{}, config{Pager: true}, options{pager: true}},
		{"reverse from config", options{}, config{Reverse: true}, options{reverse: true}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opt := tc.opt
			mergeConfig(&opt, &tc.cfg)
			if opt != tc.expected {
				t.Errorf("mergeConfig: got %+v, want %+v", opt, tc.expected)
			}
		})
	}
}

func TestModTimeFor(t *testing.T) {
	now := time.Now()
	earlier := now.Add(-time.Hour)

	tests := []struct {
		name     string
		entry    printEntry
		expected time.Time
	}{
		{"with info", printEntry{info: &fakeFileInfo{modTime: now}}, now},
		{"with nil info", printEntry{}, time.Time{}},
		{"group entry", printEntry{isGroup: true, ext: ".go"}, time.Time{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := modTimeFor(tc.entry)
			if !result.Equal(tc.expected) {
				t.Errorf("modTimeFor() = %v, want %v", result, tc.expected)
			}
		})
	}

	// Test sorting behavior: newest first
	entries := []printEntry{
		{info: &fakeFileInfo{name: "old", modTime: earlier}},
		{info: &fakeFileInfo{name: "new", modTime: now}},
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].info.ModTime().After(entries[j].info.ModTime())
	})
	if entries[0].info.Name() != "new" {
		t.Errorf("expected newest first, got %q", entries[0].info.Name())
	}
}

func TestComputeDirSize(t *testing.T) {
	tmpDir := t.TempDir()

	file1 := filepath.Join(tmpDir, "file1.txt")
	file2 := filepath.Join(tmpDir, "file2.txt")

	content1 := []byte("hello")
	content2 := []byte("world!!")

	if err := os.WriteFile(file1, content1, 0644); err != nil {
		t.Fatalf("failed to create file1: %v", err)
	}
	if err := os.WriteFile(file2, content2, 0644); err != nil {
		t.Fatalf("failed to create file2: %v", err)
	}

	subdir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subdir, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	subfile := filepath.Join(subdir, "subfile.txt")
	if err := os.WriteFile(subfile, []byte("subcontent"), 0644); err != nil {
		t.Fatalf("failed to create subfile: %v", err)
	}

	size := computeDirSize(tmpDir)
	expected := int64(len(content1) + len(content2))
	if size != expected {
		t.Errorf("computeDirSize(%q) = %d, want %d (excludes subdirectory contents)", tmpDir, size, expected)
	}

	emptyDir := filepath.Join(tmpDir, "empty")
	if err := os.Mkdir(emptyDir, 0755); err != nil {
		t.Fatalf("failed to create empty dir: %v", err)
	}
	emptySize := computeDirSize(emptyDir)
	if emptySize != 0 {
		t.Errorf("computeDirSize(empty) = %d, want 0", emptySize)
	}

	nonExistent := computeDirSize("/nonexistent/path")
	if nonExistent != 0 {
		t.Errorf("computeDirSize(nonexistent) = %d, want 0", nonExistent)
	}
}

type fakeFileInfo struct {
	name    string
	mode    fs.FileMode
	modTime time.Time
}

func (f *fakeFileInfo) Name() string       { return f.name }
func (f *fakeFileInfo) Size() int64        { return 0 }
func (f *fakeFileInfo) Mode() fs.FileMode  { return f.mode }
func (f *fakeFileInfo) ModTime() time.Time { return f.modTime }
func (f *fakeFileInfo) IsDir() bool        { return f.mode.IsDir() }
func (f *fakeFileInfo) Sys() any           { return nil }
