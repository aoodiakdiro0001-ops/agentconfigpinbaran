package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const lockName = ".agentpin.lock.json"

// LockEntry is the pinned identity of one config file.
type LockEntry struct {
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
	Lines  int    `json:"lines"`
}

// Lock is the committed pin set.
type Lock struct {
	Version int                  `json:"version"`
	Tool    string               `json:"tool"`
	Files   map[string]LockEntry `json:"files"`
}

// Names returns the pinned paths in a stable order.
func (l Lock) Names() []string {
	names := make([]string, 0, len(l.Files))
	for name := range l.Files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// TrackedFile reports whether a repository-relative path is an agent config
// that is loaded (and can run code) when a folder is opened.
func TrackedFile(rel string) bool {
	rel = path.Clean(strings.TrimPrefix(filepath.ToSlash(rel), "./"))
	base := path.Base(rel)
	switch base {
	case ".mcp.json", "mcp.json", ".cursorrules", "CLAUDE.md", "AGENTS.md", "GEMINI.md":
		return true
	case ".clinerules":
		return true
	case "settings.json", "settings.local.json":
		return strings.HasPrefix(rel, ".claude/")
	case "copilot-instructions.md":
		return strings.HasPrefix(rel, ".github/") || !strings.Contains(rel, "/")
	}
	if strings.HasPrefix(rel, ".cursor/rules/") && strings.HasSuffix(rel, ".mdc") {
		return true
	}
	if strings.HasPrefix(rel, ".clinerules/") {
		return true
	}
	if strings.HasPrefix(rel, ".claude/rules/") && strings.HasSuffix(rel, ".md") {
		return true
	}
	return false
}

// FindConfigs walks the repository (never through .git, node_modules, vendor
// or target) and returns the tracked files, skipping symlinks.
func FindConfigs(root string) ([]string, error) {
	var found []string
	err := filepath.Walk(root, func(current string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, err := filepath.Rel(root, current)
		if err != nil || rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if info.IsDir() {
			switch info.Name() {
			case ".git", "node_modules", "vendor", "target":
				return filepath.SkipDir
			}
			return nil
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if TrackedFile(rel) {
			found = append(found, rel)
		}
		return nil
	})
	sort.Strings(found)
	return found, err
}

// HashFile pins one file: SHA-256, size and line count.
func HashFile(root, rel string) (LockEntry, error) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if err != nil {
		return LockEntry{}, err
	}
	if !info.Mode().IsRegular() {
		return LockEntry{}, fmt.Errorf("%s is not a regular file", rel)
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return LockEntry{}, err
	}
	sum := sha256.Sum256(data)
	return LockEntry{
		SHA256: hex.EncodeToString(sum[:]),
		Bytes:  int64(len(data)),
		Lines:  strings.Count(string(data), "\n"),
	}, nil
}

// BuildLock pins every tracked file under root.
func BuildLock(root string) (Lock, error) {
	names, err := FindConfigs(root)
	if err != nil {
		return Lock{}, err
	}
	lock := Lock{Version: 1, Tool: "agentconfigpinbaran " + version,
		Files: map[string]LockEntry{}}
	for _, name := range names {
		entry, err := HashFile(root, name)
		if err != nil {
			continue
		}
		lock.Files[name] = entry
	}
	return lock, nil
}

// ReadLock loads the committed pin set.
func ReadLock(root string) (Lock, error) {
	data, err := os.ReadFile(filepath.Join(root, lockName))
	if err != nil {
		return Lock{}, err
	}
	var lock Lock
	if err := json.Unmarshal(data, &lock); err != nil {
		return Lock{}, fmt.Errorf("%s: %w", lockName, err)
	}
	if lock.Files == nil {
		lock.Files = map[string]LockEntry{}
	}
	return lock, nil
}

// WriteLock saves the pin set.
func WriteLock(root string, lock Lock) error {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(root, lockName), data, 0o644)
}

// VerifyResult lists what drifted from the lock.
type VerifyResult struct {
	Modified []string
	Added    []string
	Removed  []string
}

// Clean reports whether nothing drifted.
func (r VerifyResult) Clean() bool {
	return len(r.Modified)+len(r.Added)+len(r.Removed) == 0
}

// Verify re-hashes the repository and compares it with the lock.
func Verify(root string, lock Lock) (VerifyResult, error) {
	current, err := BuildLock(root)
	if err != nil {
		return VerifyResult{}, err
	}
	var result VerifyResult
	for name, entry := range current.Files {
		old, ok := lock.Files[name]
		if !ok {
			result.Added = append(result.Added, name)
			continue
		}
		if old.SHA256 != entry.SHA256 {
			result.Modified = append(result.Modified, name)
		}
	}
	for name := range lock.Files {
		if _, ok := current.Files[name]; !ok {
			result.Removed = append(result.Removed, name)
		}
	}
	sort.Strings(result.Modified)
	sort.Strings(result.Added)
	sort.Strings(result.Removed)
	return result, nil
}

type mcpConfig struct {
	MCPServers map[string]struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	} `json:"mcpServers"`
}

// CheckMCPServers flags npx/uvx servers without a pinned version.
func CheckMCPServers(root string) ([]string, error) {
	names, err := FindConfigs(root)
	if err != nil {
		return nil, err
	}
	var findings []string
	for _, name := range names {
		base := path.Base(name)
		if base != ".mcp.json" && base != "mcp.json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		var config mcpConfig
		if err := json.Unmarshal(data, &config); err != nil {
			findings = append(findings, name+": invalid JSON")
			continue
		}
		for server, entry := range config.MCPServers {
			joined := strings.Join(append([]string{entry.Command}, entry.Args...), " ")
			if !strings.Contains(joined, "npx") && !strings.Contains(joined, "uvx") {
				continue
			}
			pinned := false
			for _, arg := range entry.Args {
				if strings.HasPrefix(arg, "-") {
					continue
				}
				if strings.HasPrefix(arg, "@") {
					if strings.Count(arg, "@") >= 2 && !strings.HasSuffix(arg, "@latest") {
						pinned = true
					}
					continue
				}
				if strings.Contains(arg, "@") && !strings.HasSuffix(arg, "@latest") {
					pinned = true
				}
			}
			if !pinned || strings.Contains(joined, "@latest") {
				findings = append(findings, fmt.Sprintf("%s: server %q is not pinned (%s)",
					name, server, joined))
			}
		}
	}
	sort.Strings(findings)
	return findings, nil
}
