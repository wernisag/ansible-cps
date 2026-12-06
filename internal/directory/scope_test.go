package directory

import (
	"os"
	"path/filepath"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

func testScopes() []TenantScope {
	return []TenantScope{
		{Name: "corp", DN: "dc=corp,dc=example,dc=com"},
		{Name: "branch", DN: "ou=branch,dc=corp,dc=example,dc=com"},
	}
}

// AC: AC-FR15-6
func TestMostNestedScopeWins(t *testing.T) {
	name, ok := Attribute("cn=ws01,ou=branch,dc=corp,dc=example,dc=com", testScopes())
	if !ok || name != "branch" {
		t.Fatalf("most nested scope must win: %s %v", name, ok)
	}
	name, ok = Attribute("cn=ws02,ou=other,dc=corp,dc=example,dc=com", testScopes())
	if !ok || name != "corp" {
		t.Fatalf("object outside branch belongs to corp: %s %v", name, ok)
	}
}

// AC: AC-FR15-4
func TestAttributeUnknown(t *testing.T) {
	_, ok := Attribute("cn=user,dc=elsewhere,dc=net", testScopes())
	if ok {
		t.Fatal("object outside all scopes must be tenant_unknown")
	}
}

// AC: AC-FR15-5
func TestComputerOutOfScopesUnplannable(t *testing.T) {
	_, ok := Attribute("cn=ws99,dc=other,dc=example,dc=com", testScopes())
	if ok {
		t.Fatal("computer outside all tenant scopes must not be attributable")
	}
}

func TestDNWithinSharedCases(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dn-cases.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Contains []struct {
			Scope  string
			Object string
			Want   bool
		}
	}
	if err := yaml.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases.Contains {
		if got := dnWithin(c.Object, c.Scope); got != c.Want {
			t.Errorf("dnWithin(%q,%q) = %v want %v", c.Object, c.Scope, got, c.Want)
		}
	}
}

func TestScopeDNFromValue(t *testing.T) {
	if got := ScopeDNFromValue("domain", "Corp.Example.COM"); got != "dc=corp,dc=example,dc=com" {
		t.Fatalf("domain scope: %s", got)
	}
	if got := ScopeDNFromValue("dn", "OU=B, DC=corp, DC=com"); got != "ou=b,dc=corp,dc=com" {
		t.Fatalf("dn scope: %s", got)
	}
}
