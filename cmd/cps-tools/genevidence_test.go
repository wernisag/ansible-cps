package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenEventTypesIdempotent(t *testing.T) {
	root := t.TempDir()
	src, err := os.ReadFile(filepath.Join("..", "..", "docs", "05-evidence.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "api"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "docs", "05-evidence.md")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := genEventTypes(root); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := genEventTypes(root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("event-types generation must be idempotent")
	}
	if !strings.Contains(string(first), "| `catalog.changed` |") {
		t.Fatal("generated table must contain catalog.changed")
	}
	y, err := os.ReadFile(filepath.Join(root, "api", "event-types.gen.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(y), "- rbac.bootstrap_admin_created") {
		t.Fatal("OpenAPI enum must contain bootstrap event")
	}
}
