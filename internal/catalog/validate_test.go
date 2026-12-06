package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// AC: AC-FR02-1
func TestSchemaViolationRejectedWithField(t *testing.T) {
	cases := []struct {
		name      string
		kind      string
		yaml      string
		wantField string
	}{
		{
			"unknown field", "software",
			"id: x\nname: X\ndescription: d\ncategories: [c]\nplatforms: {}\nbogus_field: 1\n",
			"bogus_field",
		},
		{
			"missing name", "software",
			"id: x\ndescription: d\ncategories: [c]\nplatforms: {}\n",
			"name",
		},
		{
			"bad manager", "software",
			"id: x\nname: X\ndescription: d\ncategories: [c]\nplatforms:\n  windows:\n    manager: pacman\n    package: p\n",
			"manager",
		},
		{
			"choco without package", "software",
			"id: x\nname: X\ndescription: d\ncategories: [c]\nplatforms:\n  windows:\n    manager: choco\n",
			"package",
		},
		{
			"file without artifact", "software",
			"id: x\nname: X\ndescription: d\ncategories: [c]\nplatforms:\n  windows:\n    manager: file\n    installer: msi\n",
			"artifact",
		},
		{
			"bad sha256", "software",
			"id: x\nname: X\ndescription: d\ncategories: [c]\nplatforms:\n  windows:\n    manager: file\n    installer: msi\n    artifact: { id: a.msi, sha256: zzz }\n",
			"sha256",
		},
		{
			"empty categories", "software",
			"id: x\nname: X\ndescription: d\ncategories: []\nplatforms: {}\n",
			"categories",
		},
		{
			"bad principal type", "grant",
			"id: g\nprincipal: { type: computer, domain: corp.example.com, sam: G }\n",
			"type",
		},
		{
			"category missing name", "category",
			"id: c\n",
			"name",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Validate(c.kind, []byte(c.yaml))
			if err == nil {
				t.Fatal("schema violation must be rejected")
			}
			if !strings.Contains(err.Error(), c.wantField) {
				t.Fatalf("error must name field %q, got: %v", c.wantField, err)
			}
		})
	}
}

func TestValidFixturesPass(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "catalog")
	for _, kind := range Kinds() {
		entries, err := os.ReadDir(filepath.Join(root, kind))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) == 0 {
			t.Fatalf("no fixtures for %s", kind)
		}
		for _, e := range entries {
			data, err := os.ReadFile(filepath.Join(root, kind, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if err := Validate(kind, data); err != nil {
				t.Fatalf("%s/%s: %v", kind, e.Name(), err)
			}
		}
	}
}

func TestSchemaDeterministic(t *testing.T) {
	for _, kind := range Kinds() {
		a, err := SchemaJSON(kind)
		if err != nil {
			t.Fatal(err)
		}
		b, err := SchemaJSON(kind)
		if err != nil {
			t.Fatal(err)
		}
		if string(a) != string(b) {
			t.Fatalf("%s: schema generation not deterministic", kind)
		}
	}
}
