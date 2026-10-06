# tree

A modern, fast implementation of the classic UNIX `tree` command written in Go, optimized for developers working in modern terminal environments and large codebases.

![tree screenshot](./img/shot.png)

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
* Sizes are shown by default in human-readable format.
* Colors are enabled by default in terminals.
* Hidden files are hidden by default, but can be revealed using either `-a` or `-H`.

5. **Nerd Font Icons (`-n`)**
   Display file and directory icons using Nerd Fonts for a visual, modern look.

6. **Directory Size Display**
   Directories show the total size of files directly contained within them (not recursively), marked with a `↓` symbol in terminals. This helps you quickly identify which directories contain large files.

## Installation

Assuming you have [Go](https://golang.org/) installed:

```bash
go install github.com/akhenakh/tree@latest
```

## Usage

Run it in your current directory:
```bash
tree
```

**Common Options:**
* `-nc` : Disable colored output.
* `-g <int>` : Group files by extension if count exceeds `<int>` (default: 6).
* `-ns` : Do not show file and directory sizes.
* `-nh` : Print sizes in raw bytes instead of human-readable format.
* `-n` : Use Nerd Fonts icons for files and directories.
* `-a` or `-H` : Show hidden files (and bypass `.gitignore`).
* `-L <int>` : Limit the depth of the directory tree.
* `-d` : List directories only.
* `-t` : Sort by modification time, newest first.
* `-r` : Reverse the sort order (with `-t`, oldest first).
* `-P` : Use pager to display output (respects `$PAGER`, defaults to `less` with UTF-8 support).
* `--nodirsize` : Do not display size for directories (files still show sizes).
* `--help` : View all available flags.

**Example: Detailed, grouped output with Nerd Font icons**
```bash
tree -g 10 -L 3 -n
```

## Configuration

`tree` supports configuration via a YAML config file and environment variables. Settings are loaded in this order of precedence (highest to lowest):

1. **CLI flags** - Command-line arguments always take priority
2. **Environment variables** - Override config file defaults
3. **Config file** - Persistent user defaults
4. **Built-in defaults**

### Config File Location

The config file is located at:
- `$XDG_CONFIG_HOME/tree/config.yaml` (if `XDG_CONFIG_HOME` is set)
- `~/.config/tree/config.yaml` (default on Linux/macOS)

### Config File Format

Create a `config.yaml` file with any of the following options:

```yaml
# Show hidden files by default
all: false

# List directories only
dirsOnly: false

# Max depth level (-1 for unlimited)
level: -1

# List directories before files
dirsFirst: false

# Sort by modification time, newest first
sortRecent: false

# Reverse the sort order
reverse: false

# Print full path
fullPath: false

# Show file permissions
showPerm: false

# Hide file sizes
noSize: false

# Show raw bytes instead of human-readable
noHuman: false

# Disable colors
noColor: false

# Enable Nerd Font icons
nerdFont: false

# File count threshold for grouping
groupCount: 6

# Disable directory/file count report
noReport: false

# Do not display size for directories (only for files)
noDirSize: false

# Use pager to display output
pager: false
```

### Environment Variables

All config options can be set via environment variables:

| Variable | Description |
|----------|-------------|
| `TREE_ALL` | Show hidden files (`true`/`false`) |
| `TREE_DIRS_ONLY` | List directories only |
| `TREE_LEVEL` | Max display depth |
| `TREE_DIRS_FIRST` | List directories before files |
| `TREE_SORT_RECENT` | Sort by modification time, newest first |
| `TREE_REVERSE` | Reverse the sort order |
| `TREE_FULL_PATH` | Print full path prefix |
| `TREE_SHOW_PERM` | Print file permissions |
| `TREE_NO_SIZE` | Hide file sizes |
| `TREE_NO_HUMAN` | Raw bytes instead of human-readable |
| `TREE_NO_COLOR` | Disable colors |
| `TREE_NERD_FONT` | Enable Nerd Font icons |
| `TREE_GROUP_COUNT` | File grouping threshold |
| `TREE_NO_REPORT` | Disable count report |
| `TREE_NO_DIR_SIZE` | Do not display size for directories |
| `TREE_PAGER` | Use pager to display output |

**Example:** Enable Nerd Font icons globally via environment:
```bash
export TREE_NERD_FONT=true
tree
```
