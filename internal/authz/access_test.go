package authz

import (
	"reflect"
	"testing"
)

func grp(domain, sam string) PrincipalRef {
	return PrincipalRef{Type: "group", Domain: domain, SAM: sam}
}

func usr(domain, sam string) PrincipalRef {
	return PrincipalRef{Type: "user", Domain: domain, SAM: sam}
}

func testCatalog() CatalogView {
	return CatalogView{
		Software: []SoftwareRef{
			{ID: "vscode", Categories: []string{"programming"}},
			{ID: "git", Categories: []string{"programming", "tools"}},
			{ID: "photoshop", Categories: []string{"graphics"}},
			{ID: "7zip", Categories: []string{"tools"}},
			{ID: "orphan", Categories: []string{"tools"}},
		},
		Categories: []CategoryRef{{ID: "programming"}, {ID: "graphics"}, {ID: "tools"}},
		Grants: []GrantRef{
			{ID: "g-prog", Principal: grp("corp.example.com", "software_programming"), Categories: []string{"programming"}},
			{ID: "g-graphics", Principal: grp("corp.example.com", "software_graphical_design"), Categories: []string{"graphics"}},
			{ID: "g-7zip", Principal: grp("corp.example.com", "sw-7zip"), Software: []string{"7zip"}},
			{ID: "g-user", Principal: usr("corp.example.com", "petrov"), Software: []string{"photoshop"}},
			{ID: "g-other-domain", Principal: grp("other.example.com", "software_programming"), Categories: []string{"graphics"}},
		},
	}
}

func subject(groups ...PrincipalRef) Subject {
	return Subject{SID: "S-1-5-21-1", User: usr("corp.example.com", "ivanov"), Groups: groups, GroupsKnown: true}
}

// AC: AC-FR03-1
func TestGroupCategoryGrant(t *testing.T) {
	a, err := SoftwareAccess(subject(grp("corp.example.com", "software_programming")), testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Visible, []string{"git", "vscode"}) {
		t.Fatalf("visible: %v", a.Visible)
	}
	if len(a.Grounds["vscode"]) != 1 || a.Grounds["vscode"][0].ViaCategory != "programming" {
		t.Fatalf("grounds must record category path: %v", a.Grounds["vscode"])
	}
}

// AC: AC-FR02-2
func TestNoGrantPathInvisible(t *testing.T) {
	a, err := SoftwareAccess(subject(grp("corp.example.com", "nobody")), testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Visible) != 0 {
		t.Fatalf("apps without granting path must be invisible: %v", a.Visible)
	}
}

// AC: AC-FR03-3
func TestRecomputeEachCallWithGrounds(t *testing.T) {
	c := testCatalog()
	s1 := subject(grp("corp.example.com", "software_programming"))
	a1, err := SoftwareAccess(s1, c)
	if err != nil {
		t.Fatal(err)
	}
	s2 := subject(grp("corp.example.com", "software_graphical_design"))
	a2, err := SoftwareAccess(s2, c)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(a1.Visible, a2.Visible) {
		t.Fatal("membership change between calls must change the decision (no cache)")
	}
	if a2.Grounds["photoshop"][0].GrantID != "g-graphics" {
		t.Fatalf("grounds must reflect the new membership: %v", a2.Grounds["photoshop"])
	}
}

// AC: AC-FR03-4
func TestFailClosedDirectoryUnavailable(t *testing.T) {
	s := subject()
	s.GroupsKnown = false
	_, err := SoftwareAccess(s, testCatalog())
	d, ok := err.(Deny)
	if !ok || d.Reason != "directory_unavailable" {
		t.Fatalf("AD down must fail closed with directory_unavailable, got %v", err)
	}
}

// AC: AC-FR03-5
func TestNestedGroupAccess(t *testing.T) {
	// directory разворачивает вложенность: группа B вложена в software_programming,
	// во входе субъекта — уже развёрнутый состав.
	s := subject(grp("corp.example.com", "team-b"), grp("corp.example.com", "software_programming"))
	a, err := SoftwareAccess(s, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !containsStr(a.Visible, "vscode") {
		t.Fatalf("nested membership must grant access: %v", a.Visible)
	}
}

// AC: AC-FR03-6
func TestSameSAMDifferentDomain(t *testing.T) {
	s := subject(grp("other.example.com", "software_programming"))
	a, err := SoftwareAccess(s, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Visible, []string{"photoshop"}) {
		t.Fatalf("only the grant of the matching domain applies: %v", a.Visible)
	}
	s2 := subject(grp("corp.example.com", "software_programming"))
	a2, err := SoftwareAccess(s2, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if containsStr(a2.Visible, "photoshop") {
		t.Fatal("corp group must not receive other-domain grant")
	}
}

// AC: AC-FR03-7
func TestDirectSoftwareGrant(t *testing.T) {
	s := subject(grp("corp.example.com", "sw-7zip"))
	a, err := SoftwareAccess(s, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Visible, []string{"7zip"}) {
		t.Fatalf("direct grant: %v", a.Visible)
	}
	if a.Grounds["7zip"][0].ViaCategory != "" {
		t.Fatal("direct grant ground must have empty ViaCategory")
	}
}

// AC: AC-FR03-8
func TestUnionShownOnceAllGrounds(t *testing.T) {
	s := subject(
		grp("corp.example.com", "software_programming"),
		grp("corp.example.com", "sw-7zip"),
	)
	c := testCatalog()
	c.Grants = append(c.Grants, GrantRef{ID: "g-tools", Principal: grp("corp.example.com", "sw-7zip"), Categories: []string{"tools"}})
	a, err := SoftwareAccess(s, c)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, id := range a.Visible {
		if id == "7zip" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("app must be shown once: %v", a.Visible)
	}
	if len(a.Grounds["7zip"]) != 2 {
		t.Fatalf("all grounds must be listed: %v", a.Grounds["7zip"])
	}
}

// AC: AC-FR03-9
func TestRemovedMembershipRevokes(t *testing.T) {
	c := testCatalog()
	before := subject(grp("corp.example.com", "software_programming"))
	a1, err := SoftwareAccess(before, c)
	if err != nil {
		t.Fatal(err)
	}
	after := subject() // исключён из группы
	a2, err := SoftwareAccess(after, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(a1.Visible) == 0 || len(a2.Visible) != 0 {
		t.Fatalf("removal must revoke access: before=%v after=%v", a1.Visible, a2.Visible)
	}
}

// AC: AC-FR03-10
func TestUserPrincipalGrant(t *testing.T) {
	s := subject()
	s.User = usr("corp.example.com", "petrov")
	a, err := SoftwareAccess(s, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Visible, []string{"photoshop"}) {
		t.Fatalf("user grant must apply to that user only: %v", a.Visible)
	}
	other := subject()
	a2, err := SoftwareAccess(other, testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if containsStr(a2.Visible, "photoshop") {
		t.Fatal("user grant must not leak to another user")
	}
}

// AC: AC-FR03-11
func TestEmptyAccessIsNotError(t *testing.T) {
	s := subject() // нет групп вообще
	a, err := SoftwareAccess(s, testCatalog())
	if err != nil {
		t.Fatalf("empty access is not an error: %v", err)
	}
	if len(a.Visible) != 0 {
		t.Fatalf("expected empty list: %v", a.Visible)
	}
}
