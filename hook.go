package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// hookScript verifies the pins before a commit and after a checkout.
func hookScript(bin string) string {
	return fmt.Sprintf("#!/bin/sh\n# installed by agentpin - verify agent configs before they run\nexec %q verify --strict-pins\n", bin)
}

// InstallHooks writes executable pre-commit and post-checkout hooks.
// An existing hook is only replaced with force, and is backed up first.
func InstallHooks(root string, force bool) ([]string, error) {
	gitDir := filepath.Join(root, ".git")
	info, err := os.Stat(gitDir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%s is not a git repository", root)
	}
	bin, err := os.Executable()
	if err != nil {
		bin = "agentpin"
	}
	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return nil, err
	}
	var installed []string
	for _, name := range []string{"pre-commit", "post-checkout"} {
		full := filepath.Join(hooksDir, name)
		if _, err := os.Lstat(full); err == nil {
			if !force {
				return installed, fmt.Errorf("%s already exists (use --force to back it up and replace)", name)
			}
			if err := os.Rename(full, full+".agentpin-backup"); err != nil {
				return installed, err
			}
		}
		if err := os.WriteFile(full, []byte(hookScript(bin)), 0o755); err != nil {
			return installed, err
		}
		installed = append(installed, name)
	}
	return installed, nil
}
