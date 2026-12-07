package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// report — шаг 8 make verify (docs/09 §3): честно показывает, что НЕ выполнено.
// M0: контейнеров и стендов нет, интеграционные уровни not_run; Windows —
// not_run_in_ci всегда (docs/09 §1).
func report(args []string) error {
	fl := flag.NewFlagSet("report", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(*root, "docs", "09-testing.md"))
	if err != nil {
		return err
	}
	doc := string(data)
	start := strings.Index(doc, "## 1. Уровни")
	end := strings.Index(doc, "**Честность")
	if start < 0 || end < 0 {
		return fmt.Errorf("docs/09: levels table not found")
	}
	fmt.Println("verify report: what was NOT run")
	for _, line := range strings.Split(doc[start:end], "\n") {
		if !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "| Уровень") || strings.HasPrefix(line, "|---") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 6 {
			continue
		}
		level := strings.TrimSpace(cells[1])
		where := strings.TrimSpace(cells[4])
		status := "run (make test / make lint / cps-tools)"
		switch {
		case strings.Contains(level, "Windows"):
			status = "not_run_in_ci (dedicated stand, M7)"
		case strings.Contains(level, "Интеграция: AD"), strings.Contains(level, "вложенные группы и тенанты"):
			status = "not_run (CPS_TEST_LDAP_URL unset; no AD/LDAP stand in this environment)"
		case strings.Contains(level, "Интеграция"), strings.Contains(level, "Политики ключей"), strings.Contains(level, "Самопроверка"):
			status = "not_run (no containers/stands in M0 environment; arrives with the owning milestone)"
		case strings.Contains(where, "nightly"):
			status = "not_run (nightly infrastructure not set up yet)"
		}
		fmt.Printf("  %s\t%s\n", level, status)
	}
	fmt.Println("  SQ-B11 nesting strategy choice\tnot_checked (both in_chain/token_groups implemented; real-AD verification needs a stand)")
	pgStatus := "not_run (CPS_TEST_PG_DSN unset)"
	if os.Getenv("CPS_TEST_PG_DSN") != "" {
		pgStatus = "run (real PostgreSQL test DB)"
	}
	fmt.Println("  Интеграция: PostgreSQL (evidence/проекции/очередь)\t" + pgStatus)
	return nil
}
