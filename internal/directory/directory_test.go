package directory

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type searchCall struct {
	Base, Filter string
	Attrs        []string
}

type fakeConn struct {
	calls   []searchCall
	results map[string][]Entry
	err     error
}

func (f *fakeConn) Search(base, filter string, attrs []string) ([]Entry, error) {
	f.calls = append(f.calls, searchCall{base, filter, attrs})
	if f.err != nil {
		return nil, f.err
	}
	return f.results[base+"|"+filter], nil
}

func (f *fakeConn) Close() error { return nil }

type fakeDialer struct {
	conn      *fakeConn
	err       error
	failFor   map[string]bool
}

func (f fakeDialer) Dial(ctx context.Context, t TenantParams) (Conn, error) {
	if f.failFor[t.Name] {
		return nil, errors.New("connection refused")
	}
	if f.err != nil {
		return nil, f.err
	}
	return f.conn, nil
}

func tenantParams(name, nesting string) TenantParams {
	return TenantParams{
		Name: name, ScopeDN: "dc=corp,dc=example,dc=com",
		GroupsBase: "dc=corp,dc=example,dc=com", UsersBase: "dc=corp,dc=example,dc=com",
		ComputersBase: "dc=corp,dc=example,dc=com", ComputersFilter: "(objectCategory=computer)",
		Nesting: nesting,
	}
}

const userDN = "cn=ivanov,ou=users,dc=corp,dc=example,dc=com"

// AC: AC-FR03-5
func TestInChainFilter(t *testing.T) {
	conn := &fakeConn{results: map[string][]Entry{}}
	t1 := tenantParams("corp", "in_chain")
	filter := "(member:1.2.840.113556.1.4.1941:=" + escapeFilter(userDN) + ")"
	conn.results[t1.GroupsBase+"|"+filter] = []Entry{
		{DN: "cn=sw-prog,ou=groups,dc=corp,dc=example,dc=com", Attributes: map[string][]string{"sAMAccountName": {"software_programming"}}},
	}
	got, err := GroupsOfUser(context.Background(), fakeDialer{conn: conn}, t1, userDN)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "corp.example.com" || got[0].SAM != "software_programming" || got[0].Type != "group" {
		t.Fatalf("groups: %v", got)
	}
	if !strings.Contains(conn.calls[0].Filter, "1.2.840.113556.1.4.1941") {
		t.Fatalf("in_chain must use matching rule: %s", conn.calls[0].Filter)
	}
}

// AC: AC-FR03-5
func TestTokenGroups(t *testing.T) {
	conn := &fakeConn{results: map[string][]Entry{}}
	t1 := tenantParams("corp", "token_groups")
	conn.results[userDN+"|(objectClass=*)"] = []Entry{
		{DN: userDN, Attributes: map[string][]string{"tokenGroups": {"S-1-5-21-1-2-3-1001"}}},
	}
	conn.results[t1.GroupsBase+"|(objectSid=S-1-5-21-1-2-3-1001)"] = []Entry{
		{DN: "cn=sw-prog,ou=groups,dc=corp,dc=example,dc=com", Attributes: map[string][]string{"sAMAccountName": {"software_programming"}}},
	}
	got, err := GroupsOfUser(context.Background(), fakeDialer{conn: conn}, t1, userDN)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SAM != "software_programming" {
		t.Fatalf("tokenGroups resolution: %v", got)
	}
	if conn.calls[0].Base != userDN {
		t.Fatalf("tokenGroups must be read from the user object: %s", conn.calls[0].Base)
	}
}

func TestUnknownNestingStrategy(t *testing.T) {
	conn := &fakeConn{}
	_, err := GroupsOfUser(context.Background(), fakeDialer{conn: conn}, tenantParams("corp", "bogus"), userDN)
	if err == nil {
		t.Fatal("unknown nesting strategy must be an explicit error")
	}
}

// AC: AC-FR15-1
func TestPerTenantErrorOthersAnswer(t *testing.T) {
	conn := &fakeConn{results: map[string][]Entry{
		"dc=corp,dc=example,dc=com|(objectCategory=computer)": {
			{DN: "cn=ws01,dc=corp,dc=example,dc=com", Attributes: map[string][]string{"dNSHostName": {"ws01.corp.example.com"}, "operatingSystem": {"Windows"}}},
		},
	}}
	d := fakeDialer{conn: conn, failFor: map[string]bool{"down": true}}
	tenants := []TenantParams{tenantParams("corp", "in_chain"), tenantParams("down", "in_chain")}
	computers, errs := ListComputers(context.Background(), d, tenants)
	if len(computers) != 1 || computers[0].Tenant != "corp" {
		t.Fatalf("healthy tenant must answer: %v", computers)
	}
	if len(errs) != 1 || errs[0].Tenant != "down" {
		t.Fatalf("failed tenant must be reported explicitly: %v", errs)
	}
}

func TestFindComputer(t *testing.T) {
	base := "dc=corp,dc=example,dc=com"
	filter := "(&(objectCategory=computer)(dNSHostName=ws01.corp.example.com))"
	conn := &fakeConn{results: map[string][]Entry{
		base + "|" + filter: {
			{DN: "cn=ws01," + base, Attributes: map[string][]string{"dNSHostName": {"WS01.corp.example.com"}, "operatingSystem": {"Windows"}}},
		},
	}}
	d := fakeDialer{conn: conn}
	c, err := FindComputer(context.Background(), d, tenantParams("corp", "in_chain"), "WS01.CORP.EXAMPLE.COM")
	if err != nil {
		t.Fatal(err)
	}
	if c.FQDN != "ws01.corp.example.com" {
		t.Fatalf("FQDN must be normalized to lowercase: %s", c.FQDN)
	}
	if _, err := FindComputer(context.Background(), d, tenantParams("corp", "in_chain"), "missing.corp.example.com"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing computer: %v", err)
	}
}

func TestReadUserAttribute(t *testing.T) {
	conn := &fakeConn{results: map[string][]Entry{
		userDN + "|(objectClass=*)": {
			{DN: userDN, Attributes: map[string][]string{"extensionAttribute10": {"ws01.corp.example.com"}}},
		},
	}}
	v, err := ReadUserAttribute(context.Background(), fakeDialer{conn: conn}, tenantParams("corp", "in_chain"), userDN, "extensionAttribute10")
	if err != nil || v != "ws01.corp.example.com" {
		t.Fatalf("attribute read: %q %v", v, err)
	}
	empty := &fakeConn{results: map[string][]Entry{userDN + "|(objectClass=*)": {{DN: userDN, Attributes: map[string][]string{}}}}}
	v, err = ReadUserAttribute(context.Background(), fakeDialer{conn: empty}, tenantParams("corp", "in_chain"), userDN, "extensionAttribute10")
	if err != nil || v != "" {
		t.Fatalf("empty attribute is empty value, not error: %q %v", v, err)
	}
}

func TestPrincipalExists(t *testing.T) {
	base := "dc=corp,dc=example,dc=com"
	conn := &fakeConn{results: map[string][]Entry{
		base + "|(sAMAccountName=sw-7zip)": {
			{DN: "cn=sw-7zip," + base, Attributes: map[string][]string{"sAMAccountName": {"sw-7zip"}}},
		},
	}}
	d := fakeDialer{conn: conn}
	tenants := []TenantParams{tenantParams("corp", "in_chain")}
	ok, err := PrincipalExists(context.Background(), d, tenants, PrincipalRef{Type: "group", Domain: "corp.example.com", SAM: "sw-7zip"})
	if err != nil || !ok {
		t.Fatalf("existing group: %v %v", ok, err)
	}
	ok, err = PrincipalExists(context.Background(), d, tenants, PrincipalRef{Type: "group", Domain: "other.example.com", SAM: "sw-7zip"})
	if err != nil || ok {
		t.Fatalf("domain must match: %v %v", ok, err)
	}
	_, err = PrincipalExists(context.Background(), fakeDialer{err: errors.New("down")}, tenants, PrincipalRef{Type: "group", Domain: "corp.example.com", SAM: "x"})
	if err == nil {
		t.Fatal("connection failure must be an error, not not-found")
	}
}

func TestEscapeFilter(t *testing.T) {
	if got := escapeFilter("a*b(c)d\\e"); got != `a\2ab\28c\29d\5ce` {
		t.Fatalf("RFC4515 escaping: %s", got)
	}
}
