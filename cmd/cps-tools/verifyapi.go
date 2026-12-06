package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/wernisag/ansible-cps/internal/api"
	"github.com/wernisag/ansible-cps/internal/jobs"
)

// verify-api (docs/08 §4, каркас M0): биекция operationId ↔ ServerInterface,
// enum-компоненты спеки равны Go-типам-владельцам. Покрытие FR операциями и
// per-op AC-тесты — staged: на M0 все FR печатаются pending (API — M5/M6).
func verifyAPI(args []string) error {
	fl := flag.NewFlagSet("verify-api", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	spec, err := loader.LoadFromFile(filepath.Join(*root, "api", "openapi.yaml"))
	if err != nil {
		return fmt.Errorf("openapi: %w", err)
	}
	if err := spec.Validate(loader.Context); err != nil {
		return fmt.Errorf("openapi validation: %w", err)
	}
	var problems []string
	ops := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			if op.OperationID == "" {
				problems = append(problems, fmt.Sprintf("%s %s: missing operationId", method, path))
				continue
			}
			ops[op.OperationID] = true
		}
	}
	iface := reflect.TypeOf((*api.ServerInterface)(nil)).Elem()
	methods := map[string]bool{}
	for i := 0; i < iface.NumMethod(); i++ {
		methods[iface.Method(i).Name] = true
	}
	for op := range ops {
		want := strings.ToUpper(op[:1]) + op[1:]
		if !methods[want] {
			problems = append(problems, fmt.Sprintf("operation %s has no ServerInterface method %s", op, want))
		}
	}
	for m := range methods {
		found := false
		for op := range ops {
			if strings.ToUpper(op[:1])+op[1:] == m {
				found = true
			}
		}
		if !found {
			problems = append(problems, fmt.Sprintf("ServerInterface method %s has no OpenAPI operation", m))
		}
	}
	enums := []struct {
		name string
		want []string
	}{
		{"JobStatus", toStrings(jobs.AllJobStatuses())},
		{"HostStatus", toStrings(jobs.AllHostStatuses())},
		{"Verification", toStrings(jobs.AllVerifications())},
		{"Reason", toStrings(jobs.AllReasons())},
	}
	for _, e := range enums {
		ref, ok := spec.Components.Schemas[e.name]
		if !ok || ref.Value == nil {
			problems = append(problems, fmt.Sprintf("enum component %s missing from spec", e.name))
			continue
		}
		var got []string
		for _, v := range ref.Value.Enum {
			s, ok := v.(string)
			if !ok {
				problems = append(problems, fmt.Sprintf("enum %s: non-string value %v", e.name, v))
				continue
			}
			got = append(got, s)
		}
		if strings.Join(got, ",") != strings.Join(e.want, ",") {
			problems = append(problems, fmt.Sprintf("enum %s drift: spec %v, Go type %v", e.name, got, e.want))
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("verify-api failed:\n  %s", strings.Join(problems, "\n  "))
	}
	frs, err := frCoverage(*root)
	if err != nil {
		return err
	}
	fmt.Println("verify-api: operations ↔ handlers ↔ enums agree")
	fmt.Printf("verify-api: FR coverage pending (API arrives M5/M6): %s\n", strings.Join(frs, ", "))
	return nil
}

var reFR = regexp.MustCompile(`FR-\d+`)

func frCoverage(root string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(root, "docs", "08-api.md"))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "| `/") && !strings.HasPrefix(line, "| `/healthz") {
			continue
		}
		for _, fr := range reFR.FindAllString(line, -1) {
			seen[fr] = true
		}
	}
	var out []string
	for fr := range seen {
		out = append(out, fr)
	}
	sort.Strings(out)
	return out, nil
}
