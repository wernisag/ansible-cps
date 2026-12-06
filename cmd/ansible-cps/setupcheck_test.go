package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wernisag/ansible-cps/internal/config"
	"github.com/wernisag/ansible-cps/internal/directory"
)

type scFakeConn struct {
	err     error
	entries []directory.Entry
}

func (f scFakeConn) Search(base, filter string, attrs []string) ([]directory.Entry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.entries, nil
}

func (f scFakeConn) Close() error { return nil }

type scFakeDialer struct {
	conn directory.Conn
	err  error
}

func (f scFakeDialer) Dial(ctx context.Context, t directory.TenantParams) (directory.Conn, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.conn, nil
}

func scConfig(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	secret := filepath.Join(dir, "ldap-password")
	if err := os.WriteFile(secret, []byte("pw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw := readValid(t)
	raw = strings.ReplaceAll(raw, "file:/etc/cps/ldap-password", "file:"+secret)
	cfg, errs := config.Load([]byte(raw))
	if len(errs) > 0 {
		t.Fatalf("config: %v", errs)
	}
	return cfg
}

func findResult(rs []checkResult, id string) checkResult {
	for _, r := range rs {
		if r.ID == id {
			return r
		}
	}
	return checkResult{}
}

const probeUserDN = "cn=ivanov,ou=users,dc=corp,dc=example,dc=com"

func TestM4Classification(t *testing.T) {
	cfg := scConfig(t)
	groupEntry := directory.Entry{
		DN:         "cn=sw-prog,ou=groups,dc=corp,dc=example,dc=com",
		Attributes: map[string][]string{"sAMAccountName": {"software_programming"}},
	}
	ok := directoryChecks(cfg, scFakeDialer{conn: scFakeConn{entries: []directory.Entry{groupEntry}}}, "", "")
	if r := findResult(ok, "SQ-M4"); r.Status != "passed" {
		t.Fatalf("reachable directory: %+v", r)
	}
	down := directoryChecks(cfg, scFakeDialer{err: errors.New("connection refused")}, "", "")
	if r := findResult(down, "SQ-M4"); r.Status != "unknown" {
		t.Fatalf("unreachable directory must be unknown: %+v", r)
	}
	bind := directoryChecks(cfg, scFakeDialer{err: fmt.Errorf("%w: invalid credentials", directory.ErrBindFailed)}, "", "")
	if r := findResult(bind, "SQ-M4"); r.Status != "failed" {
		t.Fatalf("rejected bind must be failed: %+v", r)
	}
}

func TestM5NestingCheck(t *testing.T) {
	cfg := scConfig(t)
	conn := scFakeConn{entries: []directory.Entry{{
		DN:         "cn=sw-prog,ou=groups,dc=corp,dc=example,dc=com",
		Attributes: map[string][]string{"sAMAccountName": {"software_programming"}},
	}}}
	d := scFakeDialer{conn: conn}
	r := findResult(directoryChecks(cfg, d, "", ""), "SQ-M5")
	if r.Status != "not_checked" {
		t.Fatalf("without probe flags: %+v", r)
	}
	r = findResult(directoryChecks(cfg, d, probeUserDN, "corp.example.com/software_programming"), "SQ-M5")
	if r.Status != "passed" {
		t.Fatalf("expanded membership contains expected group: %+v", r)
	}
	r = findResult(directoryChecks(cfg, d, probeUserDN, "corp.example.com/other-group"), "SQ-M5")
	if r.Status != "failed" {
		t.Fatalf("missing expected group must fail: %+v", r)
	}
}

func TestM6BootstrapAdmin(t *testing.T) {
	cfg := scConfig(t)
	found := scFakeConn{entries: []directory.Entry{{
		DN:         "cn=cps-admin,ou=users,dc=corp,dc=example,dc=com",
		Attributes: map[string][]string{"sAMAccountName": {"cps-admin"}},
	}}}
	r := findResult(directoryChecks(cfg, scFakeDialer{conn: found}, "", ""), "SQ-M6")
	if r.Status != "passed" {
		t.Fatalf("admin found: %+v", r)
	}
	r = findResult(directoryChecks(cfg, scFakeDialer{conn: scFakeConn{}}, "", ""), "SQ-M6")
	if r.Status != "failed" {
		t.Fatalf("admin absent must fail: %+v", r)
	}
}

func TestM7AttributeCheck(t *testing.T) {
	cfg := scConfig(t)
	conn := scFakeConn{entries: []directory.Entry{{DN: probeUserDN, Attributes: map[string][]string{}}}}
	d := scFakeDialer{conn: conn}
	r := findResult(directoryChecks(cfg, d, "", ""), "SQ-M7")
	if r.Status != "not_checked" {
		t.Fatalf("without probe user: %+v", r)
	}
	r = findResult(directoryChecks(cfg, d, probeUserDN, ""), "SQ-M7")
	if r.Status != "passed" {
		t.Fatalf("readable attribute (even empty) passes: %+v", r)
	}
	r = findResult(directoryChecks(cfg, scFakeDialer{conn: scFakeConn{}}, probeUserDN, ""), "SQ-M7")
	if r.Status != "failed" {
		t.Fatalf("missing probe user must fail: %+v", r)
	}
}

func TestVaultSecretNotChecked(t *testing.T) {
	cfg := scConfig(t)
	cfg.Tenants[0].LDAP.Bind.Password = "vault:secret/cps/ldap"
	r := findResult(directoryChecks(cfg, scFakeDialer{}, "", ""), "SQ-M4")
	if r.Status != "not_checked" {
		t.Fatalf("vault-only tenants must be not_checked until M3: %+v", r)
	}
}
