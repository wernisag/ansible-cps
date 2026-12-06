package catalog

import (
	"strings"
	"testing"
)

func validSet() Set {
	return Set{
		Software:   []Software{{ID: "7zip", Name: "7-Zip", Description: "d", Categories: []string{"tools"}}},
		Categories: []Category{{ID: "tools", Name: "Инструменты"}},
		Grants: []Grant{
			{ID: "g1", Principal: Principal{Type: "group", Domain: "corp.example.com", SAM: "sw-7zip"}, Categories: []string{"tools"}},
			{ID: "g2", Principal: Principal{Type: "user", Domain: "corp.example.com", SAM: "petrov"}, Software: []string{"7zip"}},
		},
	}
}

// AC: AC-FR02-6
func TestValidateSetReferentialIntegrity(t *testing.T) {
	if p := ValidateSet(validSet()); len(p) != 0 {
		t.Fatalf("valid set must pass: %v", p)
	}
	cases := []struct {
		name      string
		mutate    func(*Set)
		wantField string
	}{
		{"grant to missing category", func(s *Set) { s.Grants[0].Categories = []string{"nope"} }, "grant.categories"},
		{"grant to missing software", func(s *Set) { s.Grants[1].Software = []string{"nope"} }, "grant.software"},
		{"software to missing category", func(s *Set) { s.Software[0].Categories = []string{"nope"} }, "software.categories"},
		{"duplicate software id", func(s *Set) { s.Software = append(s.Software, s.Software[0]) }, "software.id"},
		{"duplicate category id", func(s *Set) { s.Categories = append(s.Categories, s.Categories[0]) }, "category.id"},
		{"duplicate grant id", func(s *Set) { s.Grants = append(s.Grants, s.Grants[0]) }, "grant.id"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := validSet()
			c.mutate(&s)
			p := ValidateSet(s)
			if len(p) == 0 {
				t.Fatal("violation must be rejected")
			}
			found := false
			for _, pr := range p {
				if pr.Field == c.wantField {
					found = true
				}
			}
			if !found {
				t.Fatalf("problem must name field %q: %v", c.wantField, p)
			}
		})
	}
}

// AC: AC-FR02-4, AC-FS-31
func TestCheckGroupsWarning(t *testing.T) {
	s := validSet()
	resolve := func(domain, sam string) GroupStatus {
		if sam == "sw-7zip" {
			return GroupNotFound
		}
		return GroupExists
	}
	w := CheckGroups(s, resolve)
	if len(w) != 1 || w[0].GrantID != "g1" || w[0].Status != GroupNotFound {
		t.Fatalf("group_not_found warning must name the grant: %v", w)
	}
	if !strings.Contains(w[0].SAM, "sw-7zip") {
		t.Fatal("warning must carry the group identity")
	}
}

// AC: AC-FR02-4
func TestCheckGroupsUnknownWhenADDown(t *testing.T) {
	s := validSet()
	w := CheckGroups(s, func(domain, sam string) GroupStatus { return GroupUnknown })
	if len(w) != 1 || w[0].Status != GroupUnknown {
		t.Fatalf("unverifiable group must be unknown, not found: %v", w)
	}
	// учётные записи не проверяются через группы
	s.Grants = s.Grants[1:]
	if w := CheckGroups(s, func(domain, sam string) GroupStatus { return GroupUnknown }); len(w) != 0 {
		t.Fatalf("user principals must not be group-checked: %v", w)
	}
}
