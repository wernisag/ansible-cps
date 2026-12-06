package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wernisag/ansible-cps/internal/catalog"
)

// check-catalog: валидация фикстур по закоммиченным схемам (make verify шаг 2,
// docs/09 §3). Проверка групп в AD (AC-FR02-4) — этап M1.
func checkCatalog(args []string) error {
	fl := flag.NewFlagSet("check-catalog", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	dir := fl.String("dir", "testdata/catalog", "fixtures directory with <kind>/*.yaml")
	if err := fl.Parse(args); err != nil {
		return err
	}
	var problems []string
	for _, kind := range catalog.Kinds() {
		schemaPath := filepath.Join(*root, "api", "schemas", kind+".gen.json")
		schemaJSON, err := os.ReadFile(schemaPath)
		if err != nil {
			return err
		}
		sch, err := catalog.Compile(schemaJSON)
		if err != nil {
			return fmt.Errorf("%s: %w", schemaPath, err)
		}
		entries, err := os.ReadDir(filepath.Join(*root, *dir, kind))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".yaml") {
				continue
			}
			rel := filepath.Join(*dir, kind, e.Name())
			data, err := os.ReadFile(filepath.Join(*root, rel))
			if err != nil {
				return err
			}
			if err := catalog.ValidateData(sch, data); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", rel, err))
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("check-catalog failed:\n  %s", strings.Join(problems, "\n  "))
	}
	fmt.Println("check-catalog: fixtures valid")
	return nil
}
