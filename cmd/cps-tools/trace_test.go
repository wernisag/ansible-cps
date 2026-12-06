package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const miniReq = `
### FR-01. Test
- **AC-FR01-1.** Дано…
- **AC-FR01-2.** Дано…
### FR-02. Test
- **AC-FR02-1.** Дано… ссылка на AC-FR01-1 внутри текста не определение.
`

const miniFS = `
| ID | Ситуация |
|---|---|
| AC-FS-1 | ситуация |
| AC-FS-2 | ситуация |
`

func TestParseDefinitions(t *testing.T) {
	defined := parseDefinitions([]byte(miniReq), []byte(miniFS))
	want := []string{"AC-FR01-1", "AC-FR01-2", "AC-FR02-1", "AC-FS-1", "AC-FS-2"}
	if len(defined) != len(want) {
		t.Fatalf("got %v, want %v", defined, want)
	}
	for _, id := range want {
		if !defined[id] {
			t.Fatalf("missing %s", id)
		}
	}
}

func TestExpandToken(t *testing.T) {
	defined := map[string]bool{"AC-FR15-1": true, "AC-FR15-2": true, "AC-FR15-3": true}
	cases := []struct {
		token string
		want  []string
	}{
		{"AC-FR02-1", []string{"AC-FR02-1"}},
		{"AC-FS-33/41", []string{"AC-FS-33", "AC-FS-41"}},
		{"AC-FR03-1…3", []string{"AC-FR03-1", "AC-FR03-2", "AC-FR03-3"}},
		{"AC-FR20-1…2/6", []string{"AC-FR20-1", "AC-FR20-2", "AC-FR20-6"}},
		{"AC-FR15-*", []string{"AC-FR15-1", "AC-FR15-2", "AC-FR15-3"}},
	}
	for _, c := range cases {
		got, err := expandToken(c.token, defined)
		if err != nil {
			t.Fatalf("%s: %v", c.token, err)
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Fatalf("%s: got %v want %v", c.token, got, c.want)
		}
	}
	if _, err := expandToken("AC-FR03-3…1", defined); err == nil {
		t.Fatal("reversed range must fail")
	}
	if _, err := expandToken("AC-FR99-*", defined); err == nil {
		t.Fatal("empty wildcard must fail")
	}
}

const miniRoadmap = `
Строки «Готово» — владелец; примеры формата: AC-FR02-2/4/6, AC-FR15-*.
## M0. Каркас
- **Готово:** AC: AC-FR01-1, AC-FS-1.
## M1. Дальше
- **Готово:** AC-FR01-2, AC-FR02-1, AC-FS-2.
`

func TestParseRoadmap(t *testing.T) {
	defined := parseDefinitions([]byte(miniReq), []byte(miniFS))
	assign, err := parseRoadmap([]byte(miniRoadmap), defined)
	if err != nil {
		t.Fatal(err)
	}
	if got := assign["AC-FR01-1"]; len(got) != 1 || got[0] != "M0" {
		t.Fatalf("AC-FR01-1: %v", got)
	}
	if got := assign["AC-FR02-1"]; len(got) != 1 || got[0] != "M1" {
		t.Fatalf("AC-FR02-1: %v", got)
	}
	if _, ok := assign["AC-FR15-1"]; ok {
		t.Fatal("grammar example line must not assign ACs")
	}
	bad := "## M0.\n- **Готово:** AC-FR77-9.\n"
	if _, err := parseRoadmap([]byte(bad), defined); err == nil {
		t.Fatal("undefined AC in roadmap must fail")
	}
}

func TestParseExceptions(t *testing.T) {
	defined := parseDefinitions([]byte(miniReq), []byte(miniFS))
	doc := "| AC | Причина |\n|---|---|\n| AC-FS-2 | timing, A-11 |\n"
	except, err := parseExceptions([]byte(doc), defined)
	if err != nil {
		t.Fatal(err)
	}
	if !except["AC-FS-2"] {
		t.Fatal("AC-FS-2 must be excepted")
	}
	bad := "| AC-FR77-9 | причина |\n"
	if _, err := parseExceptions([]byte(bad), defined); err == nil {
		t.Fatal("undefined AC in exceptions must fail")
	}
}

func TestScanTestRefs(t *testing.T) {
	defined := parseDefinitions([]byte(miniReq), []byte(miniFS))
	dir := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a_test.go", "package a\n// AC: AC-FR01-1, AC-FS-1\nfunc TestX(){}\n")
	write("testdata/skip_test.go", "// AC: AC-FR77-9\n")
	tests, err := scanTestRefs(dir, defined)
	if err != nil {
		t.Fatal(err)
	}
	if len(tests["AC-FR01-1"]) != 1 || len(tests["AC-FS-1"]) != 1 {
		t.Fatalf("refs: %v", tests)
	}
	write("bad_test.go", "// AC: AC-FR77-9\n")
	if _, err := scanTestRefs(dir, defined); err == nil {
		t.Fatal("undefined ref must fail")
	}
	write("bad_test.go", "// AC: not-an-id\n")
	if _, err := scanTestRefs(dir, defined); err == nil {
		t.Fatal("malformed ref must fail")
	}
}

func TestCheckTrace(t *testing.T) {
	base := traceModel{
		defined: map[string]bool{"AC-FR01-1": true, "AC-FR01-2": true, "AC-FS-1": true},
		assign:  map[string][]string{"AC-FR01-1": {"M0"}, "AC-FR01-2": {"M1"}},
		tests:   map[string][]string{},
		except:  map[string]bool{"AC-FS-1": true},
	}
	if _, err := checkTrace(base, "M0"); err == nil || !strings.Contains(err.Error(), "AC-FR01-1") {
		t.Fatalf("due AC without test must fail: %v", err)
	}
	if _, err := checkTrace(base, "M0"); err != nil && strings.Contains(err.Error(), "AC-FR01-2") {
		t.Fatal("future AC must be pending, not failing")
	}
	base.tests["AC-FR01-1"] = []string{"a_test.go:2"}
	matrix, err := checkTrace(base, "M0")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(matrix, "\n")
	if !strings.Contains(joined, "AC-FR01-2\tpending:M1") {
		t.Fatalf("matrix must show pending: %s", joined)
	}
	if !strings.Contains(joined, "AC-FS-1\texception") {
		t.Fatalf("matrix must show exception: %s", joined)
	}
	if _, err := checkTrace(base, "M1"); err == nil {
		t.Fatal("at M1 the M1 AC must be required")
	}
	base.assign = map[string][]string{"AC-FR01-1": {"M0"}, "AC-FR01-2": {"M1"}}
	delete(base.defined, "AC-FS-1")
	base.except = map[string]bool{}
	base.defined["AC-FR02-9"] = true
	if _, err := checkTrace(base, "M0"); err == nil || !strings.Contains(err.Error(), "not assigned") {
		t.Fatalf("unassigned AC must fail: %v", err)
	}
}

// Реальные доки репозитория: вселенная AC парсится, каждый AC назначен этапу
// или имеет исключение. Покрытие тестами проверяется make verify по стадиям.
func TestRealDocsAssignmentComplete(t *testing.T) {
	read := func(rel string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", rel))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	defined := parseDefinitions(read("docs/01-requirements.md"), read("docs/06-failure-semantics.md"))
	if len(defined) < 100 {
		t.Fatalf("suspiciously few ACs: %d", len(defined))
	}
	assign, err := parseRoadmap(read("docs/10-roadmap.md"), defined)
	if err != nil {
		t.Fatal(err)
	}
	except, err := parseExceptions(read("docs/trace-exceptions.md"), defined)
	if err != nil {
		t.Fatal(err)
	}
	for id := range defined {
		if len(assign[id]) == 0 && !except[id] {
			t.Errorf("%s: not assigned to any milestone and not excepted", id)
		}
	}
}
