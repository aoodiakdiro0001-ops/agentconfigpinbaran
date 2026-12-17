package main

import "testing"

func TestIsInvisible(t *testing.T) {
	for _, r := range []rune{0x200B, 0x202E, 0x2066, 0xFEFF, 0xE0041, 0x00AD} {
		if !IsInvisible(r) {
			t.Errorf("U+%04X should be invisible", r)
		}
	}
	for _, r := range []rune{'a', ' ', '\n', 'é', '中'} {
		if IsInvisible(r) {
			t.Errorf("U+%04X should be visible", r)
		}
	}
}

func TestScanHidden(t *testing.T) {
	root := t.TempDir()
	write(t, root, "CLAUDE.md", "ok\nbad\u200bzero\nbidi\u202e here\n")
	findings, err := ScanHidden(root, "CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d finding(s): %v", len(findings), findings)
	}
	first := findings[0]
	if first.Line != 2 || first.Column != 4 || first.Codepoint != 0x200B {
		t.Fatalf("first finding: %+v", first)
	}
	if findings[1].Line != 3 || findings[1].Codepoint != 0x202E {
		t.Fatalf("second finding: %+v", findings[1])
	}
}

func TestScanTracked(t *testing.T) {
	root := t.TempDir()
	write(t, root, "CLAUDE.md", "a\u200b\n")
	write(t, root, ".mcp.json", "{}\n")
	lock, err := BuildLock(root)
	if err != nil {
		t.Fatal(err)
	}
	findings, err := ScanTracked(root, lock)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].File != "CLAUDE.md" {
		t.Fatalf("got %v", findings)
	}
}
