package cpscli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	yaml "go.yaml.in/yaml/v3"

	"github.com/wernisag/ansible-cps/internal/authz"
	"github.com/wernisag/ansible-cps/internal/catalog"
)

func loadSet(t *testing.T) catalog.Set {
	t.Helper()
	root := filepath.Join("..", "..", "testdata", "catalog")
	var set catalog.Set
	for _, kind := range catalog.Kinds() {
		entries, err := os.ReadDir(filepath.Join(root, kind))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			data, err := os.ReadFile(filepath.Join(root, kind, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			var v any
			if err := yaml.Unmarshal(data, &v); err != nil {
				t.Fatal(err)
			}
			j, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "software":
				var sw catalog.Software
				if err := json.Unmarshal(j, &sw); err != nil {
					t.Fatal(err)
				}
				set.Software = append(set.Software, sw)
			case "category":
				var c catalog.Category
				if err := json.Unmarshal(j, &c); err != nil {
					t.Fatal(err)
				}
				set.Categories = append(set.Categories, c)
			case "grant":
				var g catalog.Grant
				if err := json.Unmarshal(j, &g); err != nil {
					t.Fatal(err)
				}
				set.Grants = append(set.Grants, g)
			}
		}
	}
	return set
}

func TestCatalogViewRoundTrip(t *testing.T) {
	set := loadSet(t)
	v := CatalogView(set)
	if len(v.Software) != len(set.Software) || len(v.Categories) != len(set.Categories) || len(v.Grants) != len(set.Grants) {
		t.Fatal("view must preserve record counts")
	}
	for i, sw := range set.Software {
		if v.Software[i].ID != sw.ID || len(v.Software[i].Categories) != len(sw.Categories) {
			t.Fatalf("software %s not mapped faithfully", sw.ID)
		}
	}
	for i, g := range set.Grants {
		if v.Grants[i].ID != g.ID || v.Grants[i].Principal.SAM != g.Principal.SAM || v.Grants[i].Principal.Domain != g.Principal.Domain {
			t.Fatalf("grant %s not mapped faithfully", g.ID)
		}
	}
	// сквозная проверка: субъект в группе grant получает доступ к приложению
	s := authz.Subject{
		SID:         "S-1-5-21-1",
		User:        authz.PrincipalRef{Type: "user", Domain: "corp.example.com", SAM: "ivanov"},
		Groups:      []authz.PrincipalRef{{Type: "group", Domain: "corp.example.com", SAM: "SW-7zip"}},
		GroupsKnown: true,
	}
	a, err := authz.SoftwareAccess(s, v)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range a.Visible {
		if id == "7zip" {
			found = true
		}
	}
	if !found {
		t.Fatalf("fixture grant must yield access through the mapper: %v", a.Visible)
	}
}
