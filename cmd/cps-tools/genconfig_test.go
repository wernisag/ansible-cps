package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	yaml "go.yaml.in/yaml/v3"

	"github.com/wernisag/ansible-cps/internal/config"
)

func TestExampleYAMLParses(t *testing.T) {
	var m map[string]any
	if err := yaml.Unmarshal([]byte(exampleYAML(config.Registry())), &m); err != nil {
		t.Fatalf("generated example must be valid YAML: %v", err)
	}
}

func TestGenConfigDocsIdempotent(t *testing.T) {
	root := t.TempDir()
	src, err := os.ReadFile(filepath.Join("..", "..", "docs", "12-initial-setup.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	docPath := filepath.Join(root, "docs", "12-initial-setup.md")
	if err := os.WriteFile(docPath, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := genConfigDocs(root); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := genConfigDocs(root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("generation must be idempotent")
	}
	if !strings.Contains(string(first), "| SQ-A1 |") {
		t.Fatal("generated table must contain SQ-A1 row")
	}
}

func TestVerifyConfigDetectsDrift(t *testing.T) {
	root := t.TempDir()
	src, err := os.ReadFile(filepath.Join("..", "..", "docs", "12-initial-setup.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	docPath := filepath.Join(root, "docs", "12-initial-setup.md")
	if err := os.WriteFile(docPath, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := genConfigDocs(root); err != nil {
		t.Fatal(err)
	}
	if err := verifyConfig([]string{"--root", root}); err != nil {
		t.Fatalf("freshly generated doc must verify: %v", err)
	}
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(data), "| `0.0.0.0:8443` |", "| `127.0.0.1:9999` |", 1)
	if err := os.WriteFile(docPath, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := verifyConfig([]string{"--root", root}); err == nil {
		t.Fatal("hand-edited default in generated block must fail verify-config")
	}
}
