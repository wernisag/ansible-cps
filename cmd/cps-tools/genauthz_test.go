package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenRoleMatrixIdempotent(t *testing.T) {
	root := t.TempDir()
	src, err := os.ReadFile(filepath.Join("..", "..", "docs", "01-requirements.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "docs", "01-requirements.md")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := genRoleMatrix(root); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := genRoleMatrix(root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("matrix generation must be idempotent")
	}
	if !strings.Contains(string(first), "| Изменение настроек системы | — | — | — | вне портала (файл и CLI) |") {
		t.Fatal("generated matrix must render the out-of-portal row")
	}
	// ручная правка внутри блока перезаписывается генерацией (drift ловится git diff)
	tampered := strings.Replace(string(first), "| Управление привязками ролей (FR-21, AC-FR21-4) | — | — | — | в области |", "| Управление привязками ролей (FR-21, AC-FR21-4) | — | — | ✓ | ✓ |", 1)
	if err := os.WriteFile(path, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := genRoleMatrix(root); err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != string(first) {
		t.Fatal("generation must restore canonical matrix over hand edits")
	}
}
