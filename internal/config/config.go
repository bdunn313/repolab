// Package config manages repolab's persistent configuration stored at
// ~/.config/repolab/config.toml. It provides typed access to settings
// such as the labs directory, templates directory, and registered repos.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bdunn313/repolab/internal/pathutil"
	"github.com/spf13/viper"
)

const configFileName = "config"
const configFileType = "toml"

// RepoEntry is a registered repo in the config.
type RepoEntry struct {
	Path string `mapstructure:"path"`
}

// Config holds all repolab configuration.
type Config struct {
	LabsDir      string      `mapstructure:"labs_dir"`
	TemplatesDir string      `mapstructure:"templates_dir"`
	BranchFormat string      `mapstructure:"branch_format"`
	Repos        []RepoEntry `mapstructure:"repos"`
	// RepoDirs are watched directories whose immediate git-repo children are
	// discovered live on every Load(), distinct from explicitly registered Repos.
	RepoDirs []string `mapstructure:"repo_dirs"`

	// ResolvedRepos is Repos merged with repos discovered by scanning RepoDirs,
	// deduped by normalized absolute path. Computed by Load(); never persisted,
	// so Save() cannot accidentally bake discovered repos into `repos`.
	ResolvedRepos []RepoEntry `mapstructure:"-"`
}

// Dir returns the config directory (~/.config/repolab).
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "repolab"), nil
}

// Load reads the config file, returning defaults if it doesn't exist yet.
func Load() (*Config, error) {
	cfgDir, err := Dir()
	if err != nil {
		return nil, err
	}
	return loadFrom(cfgDir)
}

// loadFrom is the testable core of Load, accepting an explicit config directory.
func loadFrom(cfgDir string) (*Config, error) {
	v := viper.New()
	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(cfgDir)

	home, _ := os.UserHomeDir()
	v.SetDefault("labs_dir", filepath.Join(home, "Labs"))
	v.SetDefault("templates_dir", filepath.Join(home, ".config", "repolab", "templates"))
	v.SetDefault("repos", []RepoEntry{})

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	cfg.LabsDir = expandHome(cfg.LabsDir)
	cfg.TemplatesDir = expandHome(cfg.TemplatesDir)

	discovered := scanRepoDirs(cfg.RepoDirs)
	cfg.ResolvedRepos = mergeRepos(cfg.Repos, discovered)

	return &cfg, nil
}

// scanRepoDirs discovers git repos among the immediate children of each watched
// directory. Unreachable or missing directories are skipped with a stderr
// warning rather than failing the whole load. Symlinked children are followed
// via os.Stat so that symlink-to-dir entries are still considered.
func scanRepoDirs(dirs []string) []RepoEntry {
	var discovered []RepoEntry
	for _, dir := range dirs {
		norm, err := pathutil.NormalizePath(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: repo_dirs entry %q: %v\n", dir, err)
			continue
		}

		entries, err := os.ReadDir(norm)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: repo_dirs entry %q: %v\n", norm, err)
			continue
		}

		for _, entry := range entries {
			childPath := filepath.Join(norm, entry.Name())

			info, err := entry.Info()
			if err != nil {
				continue
			}
			// entry.Info() reports the symlink itself (Lstat-based); resolve
			// through it via os.Stat so symlinked repo dirs are still admitted.
			if info.Mode()&os.ModeSymlink != 0 {
				info, err = os.Stat(childPath)
				if err != nil {
					continue
				}
			}
			if !info.IsDir() {
				continue
			}

			if _, err := os.Stat(filepath.Join(childPath, ".git")); err != nil {
				continue
			}

			discovered = append(discovered, RepoEntry{Path: childPath})
		}
	}
	return discovered
}

// mergeRepos combines explicit and discovered repo entries, deduping by
// normalized absolute path. Explicit entries take precedence and appear first.
func mergeRepos(explicit, discovered []RepoEntry) []RepoEntry {
	seen := make(map[string]bool, len(explicit)+len(discovered))
	merged := make([]RepoEntry, 0, len(explicit)+len(discovered))

	for _, r := range append(append([]RepoEntry{}, explicit...), discovered...) {
		key, err := pathutil.NormalizePath(r.Path)
		if err != nil {
			key = r.Path
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, r)
	}

	return merged
}

// Save writes the config to disk.
func Save(cfg *Config) error {
	cfgDir, err := Dir()
	if err != nil {
		return err
	}
	return saveToDir(cfg, cfgDir)
}

// saveToDir is the testable core of Save, accepting an explicit config directory.
func saveToDir(cfg *Config, cfgDir string) error {
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return err
	}

	v := viper.New()
	v.Set("labs_dir", cfg.LabsDir)
	v.Set("templates_dir", cfg.TemplatesDir)
	if cfg.BranchFormat != "" {
		v.Set("branch_format", cfg.BranchFormat)
	}
	v.Set("repos", cfg.Repos)
	v.Set("repo_dirs", cfg.RepoDirs)

	cfgPath := filepath.Join(cfgDir, configFileName+"."+configFileType)
	v.SetConfigFile(cfgPath)
	v.SetConfigType(configFileType)

	return v.WriteConfigAs(cfgPath)
}

// AddRepo appends a repo path to the registered repos list and saves the config.
func AddRepo(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.Repos = append(cfg.Repos, RepoEntry{Path: path})
	return Save(cfg)
}

// RemoveRepo removes a repo by path from the registered repos list and saves the config.
func RemoveRepo(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	filtered := []RepoEntry{}
	for _, r := range cfg.Repos {
		if r.Path != path {
			filtered = append(filtered, r)
		}
	}
	cfg.Repos = filtered
	return Save(cfg)
}

// AddRepoDir appends a watched directory to repo_dirs and saves the config.
func AddRepoDir(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.RepoDirs = append(cfg.RepoDirs, path)
	return Save(cfg)
}

// RemoveRepoDir removes a watched directory from repo_dirs and saves the config.
func RemoveRepoDir(path string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	filtered := []string{}
	for _, d := range cfg.RepoDirs {
		if d != path {
			filtered = append(filtered, d)
		}
	}
	cfg.RepoDirs = filtered
	return Save(cfg)
}

// DiscoveredRepos returns the git repos found among the immediate children
// of a single watched directory. Exposed for callers (e.g. `config repo-dir
// list`/`remove`) that need per-directory discovery results rather than the
// merged ResolvedRepos view Load() produces.
func DiscoveredRepos(dir string) []RepoEntry {
	return scanRepoDirs([]string{dir})
}

// RepoDisplayName returns the short display name for a repo path.
// This is the basename with any trailing ".git" stripped (for bare repos).
func RepoDisplayName(repoPath string) string {
	return strings.TrimSuffix(filepath.Base(repoPath), ".git")
}

// ResolveRepoNames maps comma-separated short repo names to their absolute
// paths from the registered repo list. It returns an error if any name is
// unknown, if no names are provided, or if multiple registered repos share
// the same display name (ambiguous).
func ResolveRepoNames(reposFlag string, cfgRepos []RepoEntry) ([]string, error) {
	// Build lookup: display name -> list of paths (to detect collisions)
	byName := make(map[string][]string, len(cfgRepos))
	for _, r := range cfgRepos {
		name := RepoDisplayName(r.Path)
		byName[name] = append(byName[name], r.Path)
	}

	// Check for collisions among all registered repos
	var collisions []string
	for name, paths := range byName {
		if len(paths) > 1 {
			collisions = append(collisions, fmt.Sprintf("  %s:\n    %s", name, strings.Join(paths, "\n    ")))
		}
	}
	if len(collisions) > 0 {
		return nil, fmt.Errorf("ambiguous repo names — multiple repos share the same name:\n%s\nRename or relocate repos so each has a unique directory name",
			strings.Join(collisions, "\n"))
	}

	names := strings.Split(reposFlag, ",")
	var paths []string
	var unknown []string
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if entries, ok := byName[name]; ok {
			paths = append(paths, entries[0])
		} else {
			unknown = append(unknown, name)
		}
	}

	if len(unknown) > 0 {
		available := make([]string, 0, len(byName))
		for name := range byName {
			available = append(available, name)
		}
		return nil, fmt.Errorf("unknown repo(s): %s\navailable repos: %s",
			strings.Join(unknown, ", "), strings.Join(available, ", "))
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("no repos specified — provide at least one repo name")
	}

	return paths, nil
}

func expandHome(path string) string {
	if path == "" {
		return path
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
