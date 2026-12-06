package authz

import (
	"encoding/json"
	"strings"
	"testing"
)

// AC: AC-FR20-1
func TestListSearchCountOnlyAccessible(t *testing.T) {
	s := subject(grp("corp.example.com", "software_programming"))
	c := testCatalog()
	list, err := ListSoftware(s, c, RoleNone, Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "git" || list[1].ID != "vscode" {
		t.Fatalf("list must contain only accessible: %v", list)
	}
	n, err := CountSoftware(s, c, RoleNone, Filter{})
	if err != nil || n != 2 {
		t.Fatalf("count must equal accessible list size: %d %v", n, err)
	}
	found, err := ListSoftware(s, c, RoleNone, Filter{Search: "GIT"})
	if err != nil || len(found) != 1 || found[0].ID != "git" {
		t.Fatalf("search must be case-insensitive and scoped: %v %v", found, err)
	}
	hidden, err := ListSoftware(s, c, RoleNone, Filter{Search: "photoshop"})
	if err != nil || len(hidden) != 0 {
		t.Fatalf("search must not reveal hidden apps: %v", hidden)
	}
	byCat, err := ListSoftware(s, c, RoleNone, Filter{Category: "graphics"})
	if err != nil || len(byCat) != 0 {
		t.Fatalf("inaccessible category filter must be empty: %v", byCat)
	}
}

// AC: AC-FR20-3
func TestInaccessibleCategoriesHidden(t *testing.T) {
	s := subject(grp("corp.example.com", "software_programming"))
	cats, err := ListCategories(s, testCatalog(), RoleNone)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		if c.ID == "graphics" {
			t.Fatal("category without accessible apps must be hidden")
		}
	}
	if len(cats) != 2 { // programming, tools (git входит в tools)
		t.Fatalf("categories of accessible apps only: %v", cats)
	}
}

// AC: AC-FR03-2, AC-FR20-2, AC-FS-39
func TestLookupIdenticalOutput(t *testing.T) {
	s := subject(grp("corp.example.com", "software_programming"))
	c := testCatalog()
	hidden, err := LookupSoftware(s, c, RoleNone, "photoshop")
	if err != nil {
		t.Fatal(err)
	}
	missing, err := LookupSoftware(s, c, RoleNone, "does-not-exist")
	if err != nil {
		t.Fatal(err)
	}
	if hidden.Found || missing.Found {
		t.Fatal("inaccessible and nonexistent must both be not found")
	}
	hb, err := json.Marshal(hidden.Public)
	if err != nil {
		t.Fatal(err)
	}
	mb, err := json.Marshal(missing.Public)
	if err != nil {
		t.Fatal(err)
	}
	if string(hb) != string(mb) {
		t.Fatalf("public payloads must be byte-identical: %s vs %s", hb, mb)
	}
	if hidden.EvidenceReason != "no_access" || missing.EvidenceReason != "not_found" {
		t.Fatal("evidence reasons must differ internally")
	}
	if strings.Contains(string(hb), "no_access") {
		t.Fatal("evidence reason must not leak into public payload")
	}
}

// AC: AC-FR20-4
func TestDenialPayloadOmitsHiddenNames(t *testing.T) {
	s := subject()
	lookup, err := LookupSoftware(s, testCatalog(), RoleNone, "photoshop")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(lookup.Public)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "photoshop") {
		t.Fatalf("denial payload must not name hidden app: %s", b)
	}
}

// AC: AC-FR20-6
func TestRolesSeeWholeCatalog(t *testing.T) {
	s := subject() // без групп доступа к ПО
	c := testCatalog()
	for _, r := range []Role{RoleViewer, RoleEditor, RoleAdmin} {
		list, err := ListSoftware(s, c, r, Filter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != len(c.Software) {
			t.Fatalf("%s must see whole catalog: %v", r, list)
		}
		cats, err := ListCategories(s, c, r)
		if err != nil || len(cats) != len(c.Categories) {
			t.Fatalf("%s must see all categories: %v %v", r, cats, err)
		}
		lookup, err := LookupSoftware(s, c, r, "photoshop")
		if err != nil || !lookup.Found {
			t.Fatalf("%s lookup of any existing app must succeed: %v", r, err)
		}
	}
}

func TestVisibilityFailClosed(t *testing.T) {
	s := subject()
	s.GroupsKnown = false
	if _, err := ListSoftware(s, testCatalog(), RoleAdmin, Filter{}); err == nil {
		t.Fatal("AD down must fail closed even for roles")
	}
	if _, err := LookupSoftware(s, testCatalog(), RoleNone, "7zip"); err == nil {
		t.Fatal("lookup must fail closed when AD down")
	}
}
