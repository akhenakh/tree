package main

import (
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v11"
	"gopkg.in/yaml.v3"
)

type config struct {
	All            bool   `env:"TREE_ALL" yaml:"all"`
	DirsOnly       bool   `env:"TREE_DIRS_ONLY" yaml:"dirsOnly"`
	Level          int    `env:"TREE_LEVEL" yaml:"level"`
	DirsFirst      bool   `env:"TREE_DIRS_FIRST" yaml:"dirsFirst"`
	SortRecent     bool   `env:"TREE_SORT_RECENT" yaml:"sortRecent"`
	Reverse        bool   `env:"TREE_REVERSE" yaml:"reverse"`
	FullPath       bool   `env:"TREE_FULL_PATH" yaml:"fullPath"`
	ShowPerm       bool   `env:"TREE_SHOW_PERM" yaml:"showPerm"`
	NoSize         bool   `env:"TREE_NO_SIZE" yaml:"noSize"`
	NoHuman        bool   `env:"TREE_NO_HUMAN" yaml:"noHuman"`
	NoColor        bool   `env:"TREE_NO_COLOR" yaml:"noColor"`
	NerdFont       bool   `env:"TREE_NERD_FONT" yaml:"nerdFont"`
	GroupCount     int    `env:"TREE_GROUP_COUNT" yaml:"groupCount" envDefault:"-1"`
	NoReport       bool   `env:"TREE_NO_REPORT" yaml:"noReport"`
	NoDirSize      bool   `env:"TREE_NO_DIR_SIZE" yaml:"noDirSize"`
	DepthIndicator string `env:"TREE_DEPTH_INDICATOR" yaml:"depthIndicator"`
	Pager          bool   `env:"TREE_PAGER" yaml:"pager"`
}

func getDefaultConfigPath() string {
	if configDir := os.Getenv("XDG_CONFIG_HOME"); configDir != "" {
		return filepath.Join(configDir, "tree", "config.yaml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "tree", "config.yaml")
}

func loadConfig() (*config, error) {
	cfg := &config{
		Level:      -1,
		GroupCount: -1,
	}

	configPath := getDefaultConfigPath()
	if configPath != "" {
		if data, err := os.ReadFile(configPath); err == nil {
			yaml.Unmarshal(data, cfg)
		}
	}

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func mergeConfig(opt *options, cfg *config) {
	if !opt.all && cfg.All {
		opt.all = true
	}
	if !opt.dirsOnly && cfg.DirsOnly {
		opt.dirsOnly = true
	}
	if opt.level == -1 && cfg.Level != -1 {
		opt.level = cfg.Level
	}
	if !opt.dirsFirst && cfg.DirsFirst {
		opt.dirsFirst = true
	}
	if !opt.sortRecent && cfg.SortRecent {
		opt.sortRecent = true
	}
	if !opt.reverse && cfg.Reverse {
		opt.reverse = true
	}
	if !opt.fullPath && cfg.FullPath {
		opt.fullPath = true
	}
	if !opt.showPerm && cfg.ShowPerm {
		opt.showPerm = true
	}
	if !opt.noSize && cfg.NoSize {
		opt.noSize = true
	}
	if !opt.noHuman && cfg.NoHuman {
		opt.noHuman = true
	}
	if !opt.noColor && cfg.NoColor {
		opt.noColor = true
	}
	if !opt.nerdFont && cfg.NerdFont {
		opt.nerdFont = true
	}
	if opt.groupCount == -1 && cfg.GroupCount != -1 {
		opt.groupCount = cfg.GroupCount
	}
	if !opt.noReport && cfg.NoReport {
		opt.noReport = true
	}
	if !opt.noDirSize && cfg.NoDirSize {
		opt.noDirSize = true
	}
	if opt.depthIndicator == "" && cfg.DepthIndicator != "" {
		opt.depthIndicator = cfg.DepthIndicator
	}
	if !opt.pager && cfg.Pager {
		opt.pager = true
	}
}
