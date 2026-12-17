package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallHooksNeedsGit(t *testing.T) {
	if _, err := InstallHooks(t.TempDir(), false); err == nil {
		t.Fatal("expected an error outside a git repository")
	}
}

func TestInstallHooks(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git", "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	installed, err := InstallHooks(root, false)
	if err != nil || len(installed) != 2 {
		t.Fatalf("installed=%v err=%v", installed, err)
	}
	info, err := os.Stat(filepath.Join(root, ".git", "hooks", "pre-commit"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("hook is not executable")
	}
	if _, err := InstallHooks(root, false); err == nil {
		t.Fatal("expected a refusal without force")
	}
	if _, err := InstallHooks(root, true); err != nil {
		t.Fatalf("force install: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".git", "hooks", "pre-commit.agentpin-backup")); err != nil {
		t.Fatalf("backup missing: %v", err)
	}
}
