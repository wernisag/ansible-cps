package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wernisag/ansible-cps/internal/jobs"
)

func inList(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = "'" + v + "'"
	}
	return strings.Join(quoted, ",")
}

// expectedChecks — CHECK-ограничения, порождённые из Go-перечней jobs.
func expectedChecks() []string {
	return []string{
		fmt.Sprintf("ALTER TABLE jobs ADD CONSTRAINT jobs_status_check CHECK (status IN (%s));", inList(toStrings(jobs.AllJobStatuses()))),
		fmt.Sprintf("ALTER TABLE host_results ADD CONSTRAINT host_results_status_check CHECK (status IN (%s));", inList(toStrings(jobs.AllHostStatuses()))),
		fmt.Sprintf("ALTER TABLE host_results ADD CONSTRAINT host_results_verification_check CHECK (verification IN (%s));", inList(append([]string{""}, toStrings(jobs.AllVerifications())...))),
	}
}

// verifyDBEnums: перечни в CHECK-ограничениях миграций совпадают с Go-типами
// (ADR-0004). Новое значение = новый миграционный файл; дрейф ломает verify.
func verifyDBEnums(args []string) error {
	fl := flag.NewFlagSet("verify-db-enums", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(*root, "internal", "evidence", "pgstore", "migrations"))
	if err != nil {
		return err
	}
	var all strings.Builder
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(*root, "internal", "evidence", "pgstore", "migrations", e.Name()))
		if err != nil {
			return err
		}
		all.Write(b)
		all.WriteString("\n")
	}
	sql := all.String()
	var problems []string
	for _, want := range expectedChecks() {
		if !strings.Contains(sql, want) {
			problems = append(problems, "missing or drifted CHECK constraint (add a migration):\n  "+want)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("verify-db-enums failed:\n%s", strings.Join(problems, "\n"))
	}
	fmt.Println("verify-db-enums: DB CHECK constraints match Go enums")
	return nil
}
