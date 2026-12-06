package main

import (
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// trace-check: AC universe = definitions in docs/01 + AC-FS column in docs/06;
// stage assignment owner = "Готово" lines in docs/10-roadmap.md (docs/09 §2).

var (
	reACDef      = regexp.MustCompile(`(?m)^\s*-\s+\*\*(AC-FR\d{2}-\d+)\.\*\*`)
	reFSRow      = regexp.MustCompile(`(?m)^\|\s*(AC-FS-\d+)\s*\|`)
	reMilestone  = regexp.MustCompile(`^## (M\d+)\.`)
	reACToken    = regexp.MustCompile(`AC-(?:FR\d{2}|FS)-(?:\d+(?:…\d+)?|\*)(?:/(?:\d+(?:…\d+)?|\*))*`)
	reACPlain    = regexp.MustCompile(`^AC-(?:FR\d{2}|FS)-\d+$`)
	reTestRef    = regexp.MustCompile(`//\s*AC:\s*(.+)$`)
	reExceptRow  = regexp.MustCompile(`(?m)^\|\s*(AC-(?:FR\d{2}|FS)-\d+)\s*\|`)
)

type traceModel struct {
	defined map[string]bool
	assign  map[string][]string
	tests   map[string][]string
	except  map[string]bool
}

func parseDefinitions(req, fsDoc []byte) map[string]bool {
	defined := map[string]bool{}
	for _, m := range reACDef.FindAllSubmatch(req, -1) {
		defined[string(m[1])] = true
	}
	for _, m := range reFSRow.FindAllSubmatch(fsDoc, -1) {
		defined[string(m[1])] = true
	}
	return defined
}

func expandToken(token string, defined map[string]bool) ([]string, error) {
	idx := strings.LastIndex(token, "-")
	prefix, items := token[:idx+1], token[idx+1:]
	var out []string
	for _, item := range strings.Split(items, "/") {
		switch {
		case item == "*":
			found := false
			for id := range defined {
				if strings.HasPrefix(id, prefix) {
					out = append(out, id)
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("wildcard %s matches no defined AC", token)
			}
		case strings.Contains(item, "…"):
			bounds := strings.SplitN(item, "…", 2)
			lo, errLo := strconv.Atoi(bounds[0])
			hi, errHi := strconv.Atoi(bounds[1])
			if errLo != nil || errHi != nil || lo > hi {
				return nil, fmt.Errorf("bad range in %s", token)
			}
			for n := lo; n <= hi; n++ {
				out = append(out, fmt.Sprintf("%s%d", prefix, n))
			}
		default:
			out = append(out, prefix+item)
		}
	}
	sort.Strings(out)
	return out, nil
}

func parseRoadmap(doc []byte, defined map[string]bool) (map[string][]string, error) {
	assign := map[string][]string{}
	stage := ""
	for _, line := range strings.Split(string(doc), "\n") {
		if m := reMilestone.FindStringSubmatch(line); m != nil {
			stage = m[1]
			continue
		}
		if stage == "" || !strings.Contains(line, "Готово") {
			continue
		}
		for _, token := range reACToken.FindAllString(line, -1) {
			ids, err := expandToken(token, defined)
			if err != nil {
				return nil, fmt.Errorf("roadmap %s: %w", stage, err)
			}
			for _, id := range ids {
				if !defined[id] {
					return nil, fmt.Errorf("roadmap %s: %s is not a defined AC", stage, id)
				}
				assign[id] = append(assign[id], stage)
			}
		}
	}
	return assign, nil
}

func parseExceptions(doc []byte, defined map[string]bool) (map[string]bool, error) {
	except := map[string]bool{}
	for _, m := range reExceptRow.FindAllSubmatch(doc, -1) {
		id := string(m[1])
		if !defined[id] {
			return nil, fmt.Errorf("trace-exceptions: %s is not a defined AC", id)
		}
		except[id] = true
	}
	return except, nil
}

func scanTestRefs(root string, defined map[string]bool) (map[string][]string, error) {
	tests := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".qwen", "bin", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		for _, group := range file.Comments {
			for _, c := range group.List {
				m := reTestRef.FindStringSubmatch(c.Text)
				if m == nil {
					continue
				}
				line := fset.Position(c.Pos()).Line
				for _, ref := range strings.Split(m[1], ",") {
					id := strings.TrimSpace(ref)
					if !reACPlain.MatchString(id) {
						return fmt.Errorf("%s:%d: malformed AC reference %q", rel, line, id)
					}
					if !defined[id] {
						return fmt.Errorf("%s:%d: reference to undefined AC %s", rel, line, id)
					}
					tests[id] = append(tests[id], fmt.Sprintf("%s:%d", rel, line))
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return tests, nil
}

func stageNum(s string) (int, error) {
	if len(s) < 2 || s[0] != 'M' {
		return 0, fmt.Errorf("bad stage %q", s)
	}
	return strconv.Atoi(s[1:])
}

func checkTrace(m traceModel, stage string) ([]string, error) {
	cur, err := stageNum(stage)
	if err != nil {
		return nil, err
	}
	var problems []string
	var matrix []string
	ids := make([]string, 0, len(m.defined))
	for id := range m.defined {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		stages := m.assign[id]
		switch {
		case m.except[id]:
			matrix = append(matrix, fmt.Sprintf("%s\texception\t%s", id, strings.Join(m.tests[id], " ")))
			continue
		case len(stages) == 0:
			problems = append(problems, fmt.Sprintf("%s: not assigned to any milestone (10-roadmap «Готово»)", id))
			matrix = append(matrix, id+"\tunassigned\t")
			continue
		}
		due := false
		for _, s := range stages {
			n, err := stageNum(s)
			if err != nil {
				return nil, err
			}
			if n <= cur {
				due = true
			}
		}
		refs := m.tests[id]
		switch {
		case len(refs) > 0:
			matrix = append(matrix, fmt.Sprintf("%s\tcovered\t%s", id, strings.Join(refs, " ")))
		case due:
			problems = append(problems, fmt.Sprintf("%s: due at %s (stage %s) but has no test", id, strings.Join(stages, ","), stage))
			matrix = append(matrix, id+"\tmissing\t")
		default:
			matrix = append(matrix, fmt.Sprintf("%s\tpending:%s\t", id, strings.Join(stages, ",")))
		}
	}
	if len(problems) > 0 {
		return matrix, fmt.Errorf("trace-check failed:\n  %s", strings.Join(problems, "\n  "))
	}
	return matrix, nil
}

func traceCheck(args []string) error {
	fl := flag.NewFlagSet("trace-check", flag.ContinueOnError)
	stage := fl.String("stage", "M0", "current milestone; ACs of stages <= this one require tests")
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	read := func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(*root, rel))
	}
	req, err := read("docs/01-requirements.md")
	if err != nil {
		return err
	}
	fsDoc, err := read("docs/06-failure-semantics.md")
	if err != nil {
		return err
	}
	roadmap, err := read("docs/10-roadmap.md")
	if err != nil {
		return err
	}
	exDoc, err := read("docs/trace-exceptions.md")
	if err != nil {
		return err
	}
	defined := parseDefinitions(req, fsDoc)
	assign, err := parseRoadmap(roadmap, defined)
	if err != nil {
		return err
	}
	except, err := parseExceptions(exDoc, defined)
	if err != nil {
		return err
	}
	tests, err := scanTestRefs(*root, defined)
	if err != nil {
		return err
	}
	model := traceModel{defined: defined, assign: assign, tests: tests, except: except}
	matrix, checkErr := checkTrace(model, *stage)
	for _, row := range matrix {
		fmt.Println(row)
	}
	return checkErr
}
