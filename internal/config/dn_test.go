package config

import (
	"os"
	"path/filepath"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

type dnCases struct {
	Normalize []struct{ In, Want string }
	Scopes    []struct{ Type, Value, Want string }
}

func loadDNCases(t *testing.T) dnCases {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dn-cases.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var c dnCases
	if err := yaml.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Normalize) == 0 || len(c.Scopes) == 0 {
		t.Fatal("dn-cases.yaml must contain normalize and scopes cases")
	}
	return c
}

func TestNormalizeDNCases(t *testing.T) {
	for _, c := range loadDNCases(t).Normalize {
		if got := NormalizeDN(c.In); got != c.Want {
			t.Errorf("NormalizeDN(%q) = %q, want %q", c.In, got, c.Want)
		}
	}
}

func TestNormalizeScopeCases(t *testing.T) {
	for _, c := range loadDNCases(t).Scopes {
		if got := NormalizeScope(c.Type, c.Value); got != c.Want {
			t.Errorf("NormalizeScope(%q,%q) = %q, want %q", c.Type, c.Value, got, c.Want)
		}
	}
}
