package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	gitignore "github.com/sabhiram/go-gitignore"
)

// options holds CLI options.
type options struct {
	all            bool
	dirsOnly       bool
	level          int
	dirsFirst      bool
	sortRecent     bool
	reverse        bool
	fullPath       bool
	showPerm       bool
	noSize         bool
	noHuman        bool
	noColor        bool
	nerdFont       bool
	groupCount     int
	isTerminal     bool
	noReport       bool
	noDirSize      bool
	depthIndicator string
	pager          bool
}

type stats struct {
	dirs  int
	files int
	bytes int64
}

// printEntry handles standard files, directories, and our grouped files.
type printEntry struct {
	isDir    bool
	isGroup  bool
	name     string
	ext      string
	count    int
	size     int64
	info     fs.FileInfo
	fullPath string
	dirSize  int64 // Total size of directory contents
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	var opt options
	var showHelp bool
	var hiddenAlias bool

	flag.BoolVar(&showHelp, "help", false, "Display this help message and exit")
	flag.BoolVar(&opt.all, "a", cfg.All, "Show hidden files (overrides default hiding)")
	flag.BoolVar(&hiddenAlias, "H", false, "Show hidden files (alias to -a)")
	flag.BoolVar(&opt.dirsOnly, "d", cfg.DirsOnly, "List directories only")
	flag.IntVar(&opt.level, "L", cfg.Level, "Max display depth of the directory tree")
	flag.BoolVar(&opt.fullPath, "f", cfg.FullPath, "Print the full path prefix for each file")
	flag.BoolVar(&opt.showPerm, "p", cfg.ShowPerm, "Print the protections for each file")
	flag.BoolVar(&opt.noSize, "ns", cfg.NoSize, "Do not print the size in bytes of each file/dir")
	flag.BoolVar(&opt.noHuman, "nh", cfg.NoHuman, "Print sizes in raw bytes instead of human readable form")
	flag.BoolVar(&opt.noColor, "nc", cfg.NoColor, "Disable colors")
	flag.BoolVar(&opt.nerdFont, "n", cfg.NerdFont, "Use Nerd Fonts icons for files and directories")
	flag.IntVar(&opt.groupCount, "g", -1, "Group files by extension if more than <n> files in a directory")
	flag.BoolVar(&opt.dirsFirst, "dirsfirst", cfg.DirsFirst, "List directories before files")
	flag.BoolVar(&opt.sortRecent, "t", cfg.SortRecent, "Sort by modification time, newest first")
	flag.BoolVar(&opt.reverse, "r", cfg.Reverse, "Reverse the sort order")
	flag.BoolVar(&opt.noReport, "noreport", cfg.NoReport, "Turn off file/directory count at end of tree listing")
	flag.BoolVar(&opt.noDirSize, "nodirsize", cfg.NoDirSize, "Do not display size for directories (only for files)")
	flag.StringVar(&opt.depthIndicator, "D", cfg.DepthIndicator, "Show depth indicator: 'number' or 'bar'")
	flag.BoolVar(&opt.pager, "P", cfg.Pager, "Use pager to display output")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: gotree [options] [directory...]\n\nOptions:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if showHelp {
		flag.Usage()
		os.Exit(0)
	}

	if hiddenAlias {
		opt.all = true
	}

	mergeConfig(&opt, cfg)

	if opt.groupCount == -1 {
		opt.groupCount = 6
	}

	if err := validateDepthIndicator(opt.depthIndicator); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Check if stdout is a terminal
	fileInfo, _ := os.Stdout.Stat()
	opt.isTerminal = (fileInfo.Mode() & os.ModeCharDevice) != 0

	// Set up pager if requested
	if opt.pager && opt.isTerminal {
		pagerCmd := os.Getenv("PAGER")
		if pagerCmd == "" {
			pagerCmd = "less"
		}
		r, w, err := os.Pipe()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		cmd := exec.Command(pagerCmd)
		cmd.Env = append(os.Environ(), "LESSCHARSET=utf-8")
		cmd.Stdin = r
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		os.Stdout = w

		defer func() {
			_ = w.Close()
			_ = cmd.Wait()
		}()
	}

	roots := flag.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}

	for _, root := range roots {
		st, err := doTree(root, opt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		if !opt.noReport {
			fmt.Printf("\n%d directories, %d files\n", st.dirs, st.files)
		}
	}
}

func doTree(root string, opt options) (stats, error) {
	var st stats

	// Resolve root printing name
	displayRoot := root
	if !opt.fullPath {
		if base, err := filepath.Abs(root); err == nil {
			displayRoot = filepath.Base(base)
		} else {
			displayRoot = filepath.Base(root)
		}
	} else {
		if abs, err := filepath.Abs(root); err == nil {
			displayRoot = abs
		}
	}

	info, err := os.Lstat(root)
	if err != nil {
		return st, err
	}

	displayLink := displayRoot
	if opt.nerdFont {
		icon := GetIcon(displayRoot, info)
		displayLink = icon + " " + displayLink
	}

	if opt.isTerminal {
		displayLink = addColor(displayLink, info, opt)
		displayLink = addHyperlink(displayLink, root, opt)
	}

	var meta []string
	if opt.showPerm {
		meta = append(meta, modeString(info.Mode()))
	}
	if !opt.noSize {
		if info.IsDir() {
			if !opt.noDirSize {
				dirSize := computeDirSize(root)
				if !opt.noHuman {
					if opt.isTerminal {
						meta = append(meta, "↓ "+humanizeBytes(dirSize))
					} else {
						meta = append(meta, humanizeBytes(dirSize))
					}
				} else {
					if opt.isTerminal {
						meta = append(meta, fmt.Sprintf("↓ %d", dirSize))
					} else {
						meta = append(meta, fmt.Sprintf("%d", dirSize))
					}
				}
			}
		} else {
			if !opt.noHuman {
				meta = append(meta, humanizeBytes(info.Size()))
			} else {
				meta = append(meta, fmt.Sprintf("%d", info.Size()))
			}
		}
	}

	if len(meta) > 0 {
		displayLink = fmt.Sprintf("%s %s", displayLink, strings.Join(meta, " "))
	}

	fmt.Println(displayLink)

	if opt.level == 0 {
		return st, nil
	}

	if !info.IsDir() {
		st.files++
		st.bytes += info.Size()
		return st, nil
	}

	gitRoot, checkGit := getGitRoot(root)
	var ignoreMatcher *gitignore.GitIgnore
	if checkGit {
		ignoreMatcher = compileIgnores(root, gitRoot)
	}

	err = walkDir(root, "", 1, opt, &st, ignoreMatcher, gitRoot)
	return st, err
}

// computeDirSize calculates the total size of files directly in the given directory
// (not recursively into subdirectories)
func computeDirSize(path string) int64 {
	var totalSize int64
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			if info, err := entry.Info(); err == nil {
				totalSize += info.Size()
			}
		}
	}
	return totalSize
}

// depthIndicatorStr returns a depth indicator string based on the style and current depth.
// Returns empty string if no style is configured.
func depthIndicatorStr(depth int, style string) string {
	switch style {
	case "number":
		return fmt.Sprintf("[%d] ", depth)
	case "bar":
		result := make([]rune, depth)
		for i := range result {
			result[i] = '▸'
		}
		return string(result) + " "
	default:
		return ""
	}
}

// validateDepthIndicator checks if the given depth indicator style is valid.
func validateDepthIndicator(style string) error {
	if style == "" {
		return nil
	}
	switch style {
	case "number", "bar":
		return nil
	default:
		return fmt.Errorf("invalid depth indicator style %q: must be 'number' or 'bar'", style)
	}
}

func walkDir(root, prefix string, depth int, opt options, st *stats, parentMatcher *gitignore.GitIgnore, gitRoot string) error {
	var ignoreMatcher *gitignore.GitIgnore
	if gitRoot != "" && parentMatcher != nil {
		ignoreMatcher = compileIgnores(root, gitRoot)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gotree: %s: %v\n", root, err)
		return nil
	}

	var files []fs.DirEntry
	var dirs []fs.DirEntry

	for _, e := range entries {
		name := e.Name()
		if !opt.all && strings.HasPrefix(name, ".") {
			continue
		}
		if gitRoot != "" && ignoreMatcher != nil {
			relPath, _ := filepath.Rel(gitRoot, filepath.Join(root, name))
			if ignoreMatcher.MatchesPath(relPath) {
				continue
			}
		}
		if e.IsDir() {
			dirs = append(dirs, e)
		} else {
			if !opt.dirsOnly {
				files = append(files, e)
			}
		}
	}

	var dirItems []printEntry
	for _, d := range dirs {
		info, err := d.Info()
		if err != nil {
			continue
		}
		fullPath := filepath.Join(root, d.Name())
		var dirSize int64
		if !opt.noSize && !opt.noDirSize {
			dirSize = computeDirSize(fullPath)
		}
		dirItems = append(dirItems, printEntry{
			isDir:    true,
			name:     d.Name(),
			info:     info,
			fullPath: fullPath,
			dirSize:  dirSize,
		})
		st.dirs++
	}

	var fileItems []printEntry
	// Rule: If > opt.groupCount files, output the count grouped by extensions
	if len(files) > opt.groupCount {
		groups := make(map[string][]fs.DirEntry)
		for _, f := range files {
			ext := filepath.Ext(f.Name())
			groups[ext] = append(groups[ext], f)
		}

		var exts []string
		for ext := range groups {
			exts = append(exts, ext)
		}
		sort.Strings(exts)

		for _, ext := range exts {
			// If group has only 1 file, print it as a regular file
			if len(groups[ext]) == 1 {
				f := groups[ext][0]
				info, err := f.Info()
				if err != nil {
					continue
				}
				fileItems = append(fileItems, printEntry{
					isDir:    false,
					name:     f.Name(),
					info:     info,
					fullPath: filepath.Join(root, f.Name()),
				})
				st.files++
				st.bytes += info.Size()
			} else {
				// Multiple files, group them up
				var totalSize int64
				for _, f := range groups[ext] {
					info, err := f.Info()
					if err == nil {
						totalSize += info.Size()
						st.bytes += info.Size()
					}
					st.files++
				}
				fileItems = append(fileItems, printEntry{
					isGroup: true,
					ext:     ext,
					count:   len(groups[ext]),
					size:    totalSize,
					name:    ext, // use extension for sorting fallback
				})
			}
		}
	} else {
		for _, f := range files {
			info, err := f.Info()
			if err != nil {
				continue
			}
			fileItems = append(fileItems, printEntry{
				isDir:    false,
				name:     f.Name(),
				info:     info,
				fullPath: filepath.Join(root, f.Name()),
			})
			st.files++
			st.bytes += info.Size()
		}
	}

	var allItems []printEntry
	// Sort Output respecting `dirsFirst`, `sortRecent`, and `reverse`
	nameLess := func(a, b string) bool {
		if opt.reverse {
			return strings.ToLower(a) > strings.ToLower(b)
		}
		return strings.ToLower(a) < strings.ToLower(b)
	}
	modTimeLess := func(a, b time.Time) bool {
		if opt.reverse {
			return a.Before(b)
		}
		return a.After(b)
	}
	if opt.sortRecent {
		if opt.dirsFirst {
			sort.Slice(dirItems, func(i, j int) bool {
				return modTimeLess(dirItems[i].info.ModTime(), dirItems[j].info.ModTime())
			})
			sort.Slice(fileItems, func(i, j int) bool {
				return modTimeLess(modTimeFor(fileItems[i]), modTimeFor(fileItems[j]))
			})
			allItems = append(allItems, dirItems...)
			allItems = append(allItems, fileItems...)
		} else {
			allItems = append(allItems, dirItems...)
			allItems = append(allItems, fileItems...)
			sort.Slice(allItems, func(i, j int) bool {
				return modTimeLess(modTimeFor(allItems[i]), modTimeFor(allItems[j]))
			})
		}
	} else if opt.dirsFirst {
		sort.Slice(dirItems, func(i, j int) bool { return nameLess(dirItems[i].name, dirItems[j].name) })
		sort.Slice(fileItems, func(i, j int) bool { return nameLess(fileItems[i].name, fileItems[j].name) })
		allItems = append(allItems, dirItems...)
		allItems = append(allItems, fileItems...)
	} else {
		allItems = append(allItems, dirItems...)
		allItems = append(allItems, fileItems...)
		sort.Slice(allItems, func(i, j int) bool { return nameLess(allItems[i].name, allItems[j].name) })
	}

	depthInd := depthIndicatorStr(depth, opt.depthIndicator)
	for i, item := range allItems {
		last := i == len(allItems)-1
		branch := "├──"
		nextPrefix := prefix + "│   "
		if last {
			branch = "└──"
			nextPrefix = prefix + "    "
		}

		if item.isGroup {
			line := prefix + branch + depthInd + " " + formatGroup(item, opt)
			fmt.Println(line)
		} else {
			line := prefix + branch + depthInd + " " + formatEntry(item.fullPath, item.info, root, false, opt, item.dirSize)
			fmt.Println(line)

			if item.isDir {
				if opt.level < 0 || depth < opt.level {
					if err := walkDir(item.fullPath, nextPrefix, depth+1, opt, st, ignoreMatcher, gitRoot); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// Formatting Utilities

func modTimeFor(e printEntry) time.Time {
	if e.info != nil {
		return e.info.ModTime()
	}
	return time.Time{}
}

func formatEntry(fullPath string, info fs.FileInfo, root string, isRootFile bool, opt options, dirSize int64) string {
	name := info.Name()
	display := name

	if opt.fullPath {
		var base string
		if !isRootFile {
			base = root
		}
		p := fullPath
		if base != "" {
			if abs, err := filepath.Abs(fullPath); err == nil {
				p = abs
			}
		}
		display = p
	}

	displayToColor := display
	if opt.nerdFont {
		icon := GetIcon(info.Name(), info)
		displayToColor = icon + " " + display
	}

	displayLink := displayToColor
	if opt.isTerminal {
		displayLink = addColor(displayToColor, info, opt)
		displayLink = addHyperlink(displayLink, fullPath, opt)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		if target, err := os.Readlink(fullPath); err == nil {
			displayLink = fmt.Sprintf("%s -> %s", displayLink, target)
		}
	}

	var meta []string
	if opt.showPerm {
		meta = append(meta, modeString(info.Mode()))
	}
	if !opt.noSize {
		if info.IsDir() {
			// For directories, show the total size of contents with down arrow
			if !opt.noDirSize {
				if !opt.noHuman {
					if opt.isTerminal {
						meta = append(meta, "↓ "+humanizeBytes(dirSize))
					} else {
						meta = append(meta, humanizeBytes(dirSize))
					}
				} else {
					if opt.isTerminal {
						meta = append(meta, fmt.Sprintf("↓ %d", dirSize))
					} else {
						meta = append(meta, fmt.Sprintf("%d", dirSize))
					}
				}
			}
		} else {
			if !opt.noHuman {
				meta = append(meta, humanizeBytes(info.Size()))
			} else {
				meta = append(meta, fmt.Sprintf("%d", info.Size()))
			}
		}
	}

	if len(meta) > 0 {
		return fmt.Sprintf("%s %s", displayLink, strings.Join(meta, " "))
	}
	return displayLink
}

func formatGroup(entry printEntry, opt options) string {
	extName := entry.ext
	if extName == "" {
		extName = "no extension"
	} else {
		extName = "*" + extName
	}
	display := fmt.Sprintf("%d %s files", entry.count, extName)

	if opt.nerdFont {
		icon := GetExtIcon(entry.ext)
		display = icon + " " + display
	}

	if !opt.noSize {
		var sizeStr string
		if !opt.noHuman {
			sizeStr = humanizeBytes(entry.size)
		} else {
			sizeStr = fmt.Sprintf("%d", entry.size)
		}
		display += fmt.Sprintf(" %s", sizeStr)
	}

	if opt.isTerminal && !opt.noColor {
		// Highlight grouped files distinctively
		display = "\033[1;33m" + display + "\033[0m" // Bold Yellow
	}
	return display
}

func addHyperlink(text, path string, opt options) string {
	if !opt.isTerminal {
		return text
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return text
	}
	// OSC 8 Hyperlink capability
	return fmt.Sprintf("\x1b]8;;file://%s\x1b\\%s\x1b]8;;\x1b\\", abs, text)
}

func addColor(text string, info fs.FileInfo, opt options) string {
	if opt.noColor || !opt.isTerminal {
		return text
	}
	mode := info.Mode()
	switch {
	case mode.IsDir():
		return "\033[1;34m" + text + "\033[0m" // Bold Blue
	case mode&os.ModeSymlink != 0:
		return "\033[1;36m" + text + "\033[0m" // Bold Cyan
	case mode&0111 != 0:
		return "\033[1;32m" + text + "\033[0m" // Bold Green (Executable)
	default:
		return text
	}
}

// Display Metadata Functions

func humanizeBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func modeString(m fs.FileMode) string {
	var buf []byte
	switch {
	case m.IsDir():
		buf = append(buf, 'd')
	case m&os.ModeSymlink != 0:
		buf = append(buf, 'l')
	case m&os.ModeSocket != 0:
		buf = append(buf, 's')
	case m&os.ModeNamedPipe != 0:
		buf = append(buf, 'p')
	case m&os.ModeDevice != 0:
		if m&os.ModeCharDevice != 0 {
			buf = append(buf, 'c')
		} else {
			buf = append(buf, 'b')
		}
	default:
		buf = append(buf, '-')
	}

	rwx := []fs.FileMode{0400, 0200, 0100, 0040, 0020, 0010, 0004, 0002, 0001}
	for i, bit := range rwx {
		if m&bit != 0 {
			switch i % 3 {
			case 0:
				buf = append(buf, 'r')
			case 1:
				buf = append(buf, 'w')
			case 2:
				buf = append(buf, 'x')
			}
		} else {
			buf = append(buf, '-')
		}
	}

	if m&os.ModeSetuid != 0 {
		if buf[3] == 'x' {
			buf[3] = 's'
		} else {
			buf[3] = 'S'
		}
	}
	if m&os.ModeSetgid != 0 {
		if buf[6] == 'x' {
			buf[6] = 's'
		} else {
			buf[6] = 'S'
		}
	}
	if m&os.ModeSticky != 0 {
		if buf[9] == 'x' {
			buf[9] = 't'
		} else {
			buf[9] = 'T'
		}
	}
	return string(buf)
}

// Git & Gitignore Implementations

func getGitRoot(path string) (string, bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(abs, ".git")); err == nil {
			return abs, true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			break
		}
		abs = parent
	}
	return "", false
}

func compileIgnores(dir string, gitRoot string) *gitignore.GitIgnore {
	ignoreFile := filepath.Join(dir, ".gitignore")
	matcher, err := gitignore.CompileIgnoreFile(ignoreFile)
	if err != nil {
		return nil
	}
	return matcher
}


