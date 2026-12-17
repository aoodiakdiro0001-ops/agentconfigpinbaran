package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"unicode/utf8"
)

// UnicodeFinding is one invisible character that can hide instructions.
type UnicodeFinding struct {
	File      string
	Line      int
	Column    int
	Codepoint rune
}

func (f UnicodeFinding) String() string {
	return fmt.Sprintf("%s:%d:%d U+%04X", f.File, f.Line, f.Column, f.Codepoint)
}

// IsInvisible reports zero-width, bidi-control, tag and other characters that
// render as nothing but change what a model or a shell sees.
func IsInvisible(r rune) bool {
	switch {
	case r >= 0x200B && r <= 0x200F: // zero-width space..RLM
		return true
	case r == 0xFEFF: // BOM / zero-width no-break space
		return true
	case r >= 0x202A && r <= 0x202E: // bidi embeddings/overrides
		return true
	case r >= 0x2066 && r <= 0x2069: // bidi isolates
		return true
	case r >= 0x2060 && r <= 0x2064: // word joiner..invisible plus
		return true
	case r >= 0xE0000 && r <= 0xE007F: // tag block (ASCII smuggling)
		return true
	case r == 0x00AD: // soft hyphen
		return true
	}
	return false
}

// ScanHidden reads one tracked file and lists every invisible rune.
func ScanHidden(root, rel string) ([]UnicodeFinding, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	var findings []UnicodeFinding
	line, column := 1, 1
	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		if IsInvisible(r) {
			findings = append(findings, UnicodeFinding{File: rel, Line: line,
				Column: column, Codepoint: r})
		}
		if r == '\n' {
			line++
			column = 1
		} else {
			column++
		}
		i += size
	}
	return findings, nil
}

// ScanTracked scans every file in the lock.
func ScanTracked(root string, lock Lock) ([]UnicodeFinding, error) {
	var all []UnicodeFinding
	for _, name := range lock.Names() {
		findings, err := ScanHidden(root, name)
		if err == nil {
			all = append(all, findings...)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].File != all[j].File {
			return all[i].File < all[j].File
		}
		if all[i].Line != all[j].Line {
			return all[i].Line < all[j].Line
		}
		return all[i].Column < all[j].Column
	})
	return all, nil
}
