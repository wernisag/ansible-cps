package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// scan-secrets — каркас M0 (docs/09 §3 шаг 7): ищет приватные ключи среди
// tracked-файлов. Канареечные тесты логов/evidence/API/workdir — этап M3;
// область проверки честно указывается в выводе.
var rePrivateKey = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)

const canaryPath = "testdata/secrets/canary.pem"

func scanSecrets(args []string) error {
	fl := flag.NewFlagSet("scan-secrets", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	out, err := exec.Command("git", "-C", *root, "ls-files").Output()
	if err != nil {
		return fmt.Errorf("git ls-files: %w", err)
	}
	var problems []string
	for _, rel := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if rel == "" || rel == canaryPath {
			continue
		}
		data, err := os.ReadFile(filepath.Join(*root, rel))
		if err != nil {
			return err
		}
		if loc := rePrivateKey.FindIndex(data); loc != nil {
			line := bytes.Count(data[:loc[0]], []byte("\n")) + 1
			problems = append(problems, fmt.Sprintf("%s:%d: private key material", rel, line))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("scan-secrets failed:\n  %s", strings.Join(problems, "\n  "))
	}
	fmt.Println("scan-secrets: no private keys in tracked files (scope: tracked files only; logs/evidence/API/workdir canaries arrive at M3)")
	return nil
}
