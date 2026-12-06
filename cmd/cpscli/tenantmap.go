// Package cpscli — общие границы cmd-бинарников: маппинг config → directory
// и разрешение file:-секретов. Единственный владелец этого маппинга
// (принцип 5); доменные модули остаются чистыми (docs/02).
package cpscli

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wernisag/ansible-cps/internal/config"
	"github.com/wernisag/ansible-cps/internal/directory"
)

var ErrVaultNotImplemented = errors.New("vault secret store arrives at M3")

// ResolveSecret: file:-ссылки читаются с диска; vault: — этап M3.
func ResolveSecret(ref string) (string, error) {
	switch {
	case strings.HasPrefix(ref, "file:"):
		data, err := os.ReadFile(strings.TrimPrefix(ref, "file:"))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(data)), nil
	case strings.HasPrefix(ref, "vault:"):
		return "", ErrVaultNotImplemented
	default:
		return "", fmt.Errorf("secret reference must use a file: or vault: prefix")
	}
}

// TenantParams — маппинг config.Tenant → directory.TenantParams.
func TenantParams(t config.Tenant) (directory.TenantParams, error) {
	password, err := ResolveSecret(t.LDAP.Bind.Password)
	if err != nil {
		return directory.TenantParams{}, err
	}
	scopeDN := directory.ScopeDNFromValue(t.Scope.Type, t.Scope.Value)
	base := func(b string) string {
		if b == "" {
			return scopeDN
		}
		return b
	}
	return directory.TenantParams{
		Name:            t.Name,
		ScopeDN:         scopeDN,
		Servers:         t.LDAP.Servers,
		TLSMode:         t.LDAP.TLS.Mode,
		CAFile:          t.LDAP.TLS.CA,
		BindDN:          t.LDAP.Bind.DN,
		BindPassword:    password,
		ComputersBase:   base(t.LDAP.Computers.Base),
		ComputersFilter: t.LDAP.Computers.Filter,
		UsersBase:       base(t.LDAP.Users.Base),
		GroupsBase:      base(t.LDAP.Groups.Base),
		Nesting:         t.LDAP.Nesting,
		GlobalCatalog:   t.LDAP.Groups.GlobalCatalog,
		ConnectTimeout:  time.Duration(t.LDAP.Timeouts.Connect) * time.Second,
		QueryTimeout:    time.Duration(t.LDAP.Timeouts.Query) * time.Second,
	}, nil
}

func TenantScopes(cfg *config.Config) []directory.TenantScope {
	var out []directory.TenantScope
	for _, t := range cfg.Tenants {
		out = append(out, directory.TenantScope{Name: t.Name, DN: directory.ScopeDNFromValue(t.Scope.Type, t.Scope.Value)})
	}
	return out
}

func TenantByName(cfg *config.Config, name string) (config.Tenant, bool) {
	for _, t := range cfg.Tenants {
		if t.Name == name {
			return t, true
		}
	}
	return config.Tenant{}, false
}
