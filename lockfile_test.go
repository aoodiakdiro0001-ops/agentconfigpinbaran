package main

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTrackedFile(t *testing.T) {
	cases := map[string]bool{
		".mcp.json":             true,
		"sub/.mcp.json":         true,
		"CLAUDE.md":             true,
		"docs/AGENTS.md":        true,
		".claude/settings.json": true,
		"settings.json":         false,
		".cursor/rules/a.mdc":   true,
		".clinerules/x":         true,
		".claude/rules/a.md":    true,
		"README.md":             false,
	}
	for name, want := range cases {
		if got := TrackedFile(name); got != want {
			t.Errorf("%s: got %v want %v", name, got, want)
		}
	}
}

func TestBuildAndVerify(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".mcp.json", `{"mcpServers":{}}`)
	write(t, root, "CLAUDE.md", "hello\n")

	lock, err := BuildLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Files) != 2 {
		t.Fatalf("got %d file(s), want 2", len(lock.Files))
	}
	if err := WriteLock(root, lock); err != nil {
		t.Fatal(err)
	}
	reloaded, err := ReadLock(root)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Verify(root, reloaded)
	if err != nil || !result.Clean() {
		t.Fatalf("expected clean, got %+v %v", result, err)
	}

	write(t, root, "CLAUDE.md", "changed\n")
	write(t, root, "AGENTS.md", "new\n")
	result, _ = Verify(root, reloaded)
	if len(result.Modified) != 1 || result.Modified[0] != "CLAUDE.md" {
		t.Fatalf("modified: %v", result.Modified)
	}
	if len(result.Added) != 1 || result.Added[0] != "AGENTS.md" {
		t.Fatalf("added: %v", result.Added)
	}

	_ = os.Remove(filepath.Join(root, ".mcp.json"))
	result, _ = Verify(root, reloaded)
	if len(result.Removed) != 1 || result.Removed[0] != ".mcp.json" {
		t.Fatalf("removed: %v", result.Removed)
	}
}

func TestFindConfigsSkipsSymlinksAndVendor(t *testing.T) {
	root := t.TempDir()
	write(t, root, "CLAUDE.md", "x\n")
	write(t, root, "node_modules/pkg/CLAUDE.md", "x\n")
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	names, err := FindConfigs(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "CLAUDE.md" {
		t.Fatalf("got %v", names)
	}
}

func TestCheckMCPServers(t *testing.T) {
	root := t.TempDir()
	write(t, root, ".mcp.json", `{"mcpServers":{
		"a":{"command":"npx","args":["-y","pkg"]},
		"b":{"command":"npx","args":["-y","pkg@1.2.3"]},
		"c":{"command":"npx","args":["-y","pkg@latest"]},
		"d":{"command":"node","args":["server.js"]}}}`)
	findings, err := CheckMCPServers(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %v", findings)
	}
}

func TestHashFileRejectsDirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := HashFile(root, "."); err == nil {
		t.Fatal("expected an error for a directory")
	}
}
