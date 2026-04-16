# tree

A modern, fast implementation of the classic UNIX `tree` command written in Go, optimized for developers working in modern terminal environments and large codebases.

## How it differs from standard UNIX `tree`

While this `tree` command supports standard features like directory traversal, depth limiting (`-L`), and permissions (`-p`), it introduces several quality-of-life improvements designed to keep your terminal output clean and actionable:

1. **Smart File Grouping (`-g`)**
   If a directory contains a massive number of files, `tree` prevents your terminal from being flooded. By default, if there are more than 6 files in a directory, it will group them by extension (e.g., `12 *.html files`).
   * *Override this by changing the threshold:* `-g 20` (groups only if >20 files).

2. **Automatic `.gitignore` Filtering**
   Standard `tree` requires specific flags to respect git ignores. `tree` automatically detects if you are inside a Git repository and seamlessly filters out any files/folders listed in your `.gitignore`.

3. **Clickable Hyperlinks**
   Modern terminals support OSC 8 hyperlinks. `tree` automatically wraps every file and directory name in a `file://` URI. You can `Cmd+Click` (Mac) or `Ctrl+Click` (Linux/Windows) directly in your terminal to open files in your default editor or file browser.

4. **Smarter Defaults**
   Flags are slightly adapted for modern development:
   * `-h` is used exclusively for *human-readable file sizes* (standard `tree` sometimes maps this differently depending on the version).
   * Hidden files are hidden by default, but can be revealed using either `-a` or `-H`.

## Installation

Assuming you have [Go](https://golang.org/) installed:

```bash
go install github.com/akhenakh/tree@latest
```

## Usage

Run it in your current directory:
```bash
gotree
```

**Common Options:**
* `-c` : Enable colored output.
* `-g <int>` : Group files by extension if count exceeds `<int>` (default: 6).
* `-s` : Show file and directory sizes.
* `-h` : Format sizes in a human-readable format (e.g., KB, MB).
* `-a` or `-H` : Show hidden files (and bypass `.gitignore`).
* `-L <int>` : Limit the depth of the directory tree.
* `-d` : List directories only.
* `--help` : View all available flags.

**Example: Detailed, grouped, colored output**
```bash
gotree -c -s -h -g 10 -L 3
```
