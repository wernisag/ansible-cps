package directory

import (
	"context"
	"os"
	"testing"
	"time"
)

// Интеграция с реальным LDAP/AD (docs/09): запускается только при заданных
// CPS_TEST_LDAP_*; иначе честно skipped (not_run в отчёте make verify).
func integrationParams(t *testing.T) (TenantParams, string) {
	t.Helper()
	url := os.Getenv("CPS_TEST_LDAP_URL")
	bindDN := os.Getenv("CPS_TEST_LDAP_BIND_DN")
	password := os.Getenv("CPS_TEST_LDAP_PASSWORD")
	if url == "" || bindDN == "" || password == "" {
		t.Skip("CPS_TEST_LDAP_URL/BIND_DN/PASSWORD not set: no LDAP stand in this environment (not_run)")
	}
	base := os.Getenv("CPS_TEST_LDAP_BASE_DN")
	userDN := os.Getenv("CPS_TEST_LDAP_USER_DN")
	return TenantParams{
		Name: "integration", Servers: []string{url}, TLSMode: "ldaps",
		BindDN: bindDN, BindPassword: password,
		GroupsBase: base, UsersBase: base, ComputersBase: base,
		ComputersFilter: "(objectCategory=computer)",
		Nesting:         os.Getenv("CPS_TEST_LDAP_NESTING"),
		ConnectTimeout:  5 * time.Second,
		QueryTimeout:    30 * time.Second,
	}, userDN
}

// AC: AC-FR03-5
func TestIntegrationGroupsOfUser(t *testing.T) {
	params, userDN := integrationParams(t)
	if params.Nesting == "" {
		params.Nesting = "in_chain"
	}
	if userDN == "" {
		t.Skip("CPS_TEST_LDAP_USER_DN not set")
	}
	groups, err := GroupsOfUser(context.Background(), LDAPDialer{}, params, userDN)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("groups of %s: %v", userDN, groups)
}

// AC: AC-FR15-1
func TestIntegrationListComputers(t *testing.T) {
	params, _ := integrationParams(t)
	computers, errs := ListComputers(context.Background(), LDAPDialer{}, []TenantParams{params})
	if len(errs) > 0 {
		t.Fatalf("tenant errors: %v", errs)
	}
	t.Logf("computers: %d", len(computers))
}
