package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func validConfig(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "valid.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return writeConfig(t, string(data))
}

// AC: AC-FR18-1, AC-FS-41
func TestServerRefusesMissingRequiredParam(t *testing.T) {
	path := writeConfig(t, strings.Replace(readValid(t), "    initial: admin_confirm\n", "", 1))
	err := run([]string{"server", "--config", path})
	if err == nil {
		t.Fatal("server must not start with a missing required parameter")
	}
	if !strings.Contains(err.Error(), "ssh.host_key.initial") {
		t.Fatalf("error must name the parameter, got: %v", err)
	}
}

func readValid(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "valid.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// AC: AC-FR18-5
func TestConfigValidateOffline(t *testing.T) {
	if err := run([]string{"config", "validate", "--config", validConfig(t)}); err != nil {
		t.Fatalf("valid config must pass: %v", err)
	}
	bad := writeConfig(t, strings.Replace(readValid(t), "mode: all", "mode: banana", 1))
	err := run([]string{"config", "validate", "--config", bad})
	if err == nil || !strings.Contains(err.Error(), "run.mode") {
		t.Fatalf("bad enum must fail naming key: %v", err)
	}
}

func TestSetupCheckHonestStatuses(t *testing.T) {
	// Без LDAP-стенда и с file:-секретами, которых нет в окружении,
	// setup-check обязан честно сообщить unknown/failed по SQ-M4, а не «зелёный».
	err := run([]string{"setup-check", "--config", validConfig(t)})
	if err == nil || !strings.Contains(err.Error(), "SQ-M4") {
		t.Fatalf("setup-check without LDAP stand must report SQ-M4: %v", err)
	}
	results := offlineChecks(nil)
	for _, r := range results {
		if r.Status != "passed" {
			t.Fatalf("%s: %s", r.ID, r.Status)
		}
	}
	bad := writeConfig(t, strings.Replace(readValid(t), "mode: all", "", 1))
	err = run([]string{"setup-check", "--config", bad})
	if err == nil || !strings.Contains(err.Error(), "SQ-M1") {
		t.Fatalf("invalid config must fail SQ-M1: %v", err)
	}
	for _, c := range externalChecks {
		if c.Stage == "" {
			t.Fatalf("%s: not_checked must name the stage", c.ID)
		}
	}
}

func TestWorkerModesExplicitRefusal(t *testing.T) {
	for _, mode := range []string{"worker", "all"} {
		err := run([]string{mode})
		if err == nil || !strings.Contains(err.Error(), "not implemented") {
			t.Fatalf("%s must refuse explicitly: %v", mode, err)
		}
	}
}
