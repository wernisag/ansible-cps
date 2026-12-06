package directory

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
)

// LDAPDialer — адаптер go-ldap: TLS обязателен (ldaps/starttls), bind учёткой
// чтения, таймауты из параметров тенанта. Небезопасное соединение запрещено.
type LDAPDialer struct{}

func (LDAPDialer) Dial(ctx context.Context, t TenantParams) (Conn, error) {
	tlsCfg, err := tlsConfig(t.CAFile)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, server := range t.Servers {
		conn, err := dialServer(server, t, tlsCfg)
		if err != nil {
			lastErr = err
			continue
		}
		return conn, nil
	}
	return nil, fmt.Errorf("all servers failed: %w", lastErr)
}

func dialServer(server string, t TenantParams, tlsCfg *tls.Config) (Conn, error) {
	connectTimeout := t.ConnectTimeout
	if connectTimeout == 0 {
		connectTimeout = 5 * time.Second
	}
	queryTimeout := t.QueryTimeout
	if queryTimeout == 0 {
		queryTimeout = 30 * time.Second
	}
	opts := []ldap.DialOpt{ldap.DialWithDialer(&net.Dialer{Timeout: connectTimeout})}
	var c *ldap.Conn
	var err error
	switch t.TLSMode {
	case "ldaps":
		opts = append(opts, ldap.DialWithTLSConfig(tlsCfg))
		c, err = ldap.DialURL("ldaps://"+server, opts...)
	case "starttls":
		c, err = ldap.DialURL("ldap://"+server, opts...)
		if err == nil {
			err = c.StartTLS(tlsCfg)
		}
	default:
		return nil, fmt.Errorf("insecure or unknown TLS mode %q", t.TLSMode)
	}
	if err != nil {
		return nil, err
	}
	c.SetTimeout(queryTimeout)
	if err := c.Bind(t.BindDN, t.BindPassword); err != nil {
		c.Close()
		return nil, fmt.Errorf("%w: %s", ErrBindFailed, err)
	}
	return ldapConn{c: c, timeout: queryTimeout}, nil
}

func tlsConfig(caFile string) (*tls.Config, error) {
	cfg := &tls.Config{InsecureSkipVerify: false}
	if caFile == "" {
		return cfg, nil
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("read CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("CA file %q: no certificates", caFile)
	}
	cfg.RootCAs = pool
	return cfg, nil
}

type ldapConn struct {
	c       *ldap.Conn
	timeout time.Duration
}

func (l ldapConn) Search(base, filter string, attrs []string) ([]Entry, error) {
	req := ldap.NewSearchRequest(base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, int(l.timeout.Seconds()), false, filter, attrs, nil)
	res, err := l.c.Search(req)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(res.Entries))
	for _, e := range res.Entries {
		am := map[string][]string{}
		for _, a := range e.Attributes {
			am[a.Name] = a.Values
		}
		out = append(out, Entry{DN: e.DN, Attributes: am})
	}
	return out, nil
}

func (l ldapConn) Close() error {
	l.c.Close()
	return nil
}

// DomainFromDN — DNS-имя домена из DC-компонент DN (для маппинга на границах).
func DomainFromDN(dn string) string { return domainFromDN(dn) }

// ScopeDNFromValue — приведение значения области тенанта к DN:
// dn — как есть; domain/forest — DNS-имя в DC= компоненты.
func ScopeDNFromValue(scopeType, value string) string {
	switch scopeType {
	case "dn":
		return normalizeDN(value)
	case "domain", "forest":
		parts := strings.Split(strings.ToLower(strings.TrimSpace(value)), ".")
		for i, p := range parts {
			parts[i] = "dc=" + p
		}
		return strings.Join(parts, ",")
	default:
		return ""
	}
}
