package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDoc(t *testing.T, root, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "03-domain-model.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func realDoc(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "03-domain-model.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCheckJobsDocReal(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, realDoc(t))
	if err := checkJobsDoc(root); err != nil {
		t.Fatalf("real doc must be in sync: %v", err)
	}
}

func TestCheckJobsDocDrift(t *testing.T) {
	root := t.TempDir()
	doc := realDoc(t)
	writeDoc(t, root, strings.Replace(doc, "| `queued` | принят к выполнению |", "| `queued` | принят | \n| `bogus_state` | лишний |", 1))
	err := checkJobsDoc(root)
	if err == nil || !strings.Contains(err.Error(), "bogus_state") {
		t.Fatalf("extra doc state must fail: %v", err)
	}
	writeDoc(t, root, strings.Replace(doc, "`installer_error`", "`installer_err`", 1))
	err = checkJobsDoc(root)
	if err == nil || !strings.Contains(err.Error(), "installer_error") {
		t.Fatalf("renamed reason must fail: %v", err)
	}
}

func TestGenEnumsDeterministic(t *testing.T) {
	root := t.TempDir()
	if err := genEnums(root); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(root, "api", "enums.gen.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := genEnums(root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(root, "api", "enums.gen.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("generation must be deterministic")
	}
	if !strings.HasPrefix(string(first), "# "+genHeader) {
		t.Fatal("generated file must carry DO NOT EDIT header")
	}
}
