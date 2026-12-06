// Package directory — единственный LDAP-клиент по тенантам (ADR-0006):
// пользователи, группы (с вложенными), компьютеры, атрибуты.
// Без внутренних зависимостей (docs/02); сеть — через порт Dialer/Conn.
package directory

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotFound = errors.New("directory: object not found")

// ErrBindFailed — учётка чтения отвергнута (в отличие от недоступности сервера).
var ErrBindFailed = errors.New("directory: bind failed")

type PrincipalRef struct {
	Type   string // group | user
	Domain string
	SAM    string
}

type TenantParams struct {
	Name            string
	ScopeDN         string
	Servers         []string
	TLSMode         string // ldaps | starttls
	CAFile          string
	BindDN          string
	BindPassword    string // уже разрешённый секрет
	ComputersBase   string
	ComputersFilter string
	UsersBase       string
	GroupsBase      string
	Nesting         string // in_chain | token_groups
	GlobalCatalog   bool
	ConnectTimeout  time.Duration
	QueryTimeout    time.Duration
}

type Entry struct {
	DN         string
	Attributes map[string][]string
}

func (e Entry) Attr(name string) string {
	vs := e.Attributes[name]
	if len(vs) == 0 {
		return ""
	}
	return vs[0]
}

type Conn interface {
	Search(base, filter string, attrs []string) ([]Entry, error)
	Close() error
}

type Dialer interface {
	Dial(ctx context.Context, t TenantParams) (Conn, error)
}

type Computer struct {
	DN     string
	FQDN   string
	OS     string
	Tenant string
}

type TenantError struct {
	Tenant string
	Err    error
}

func (e TenantError) Error() string { return e.Tenant + ": " + e.Err.Error() }

// GroupsOfUser — группы пользователя с учётом вложенности (SQ-B11):
// in_chain — matching rule 1.2.840.113556.1.4.1941; token_groups — tokenGroups
// пользователя с резолвом SID → домен + sAMAccountName.
func GroupsOfUser(ctx context.Context, d Dialer, t TenantParams, userDN string) ([]PrincipalRef, error) {
	conn, err := d.Dial(ctx, t)
	if err != nil {
		return nil, fmt.Errorf("tenant %s: %w", t.Name, err)
	}
	defer conn.Close()
	switch t.Nesting {
	case "in_chain":
		filter := "(member:1.2.840.113556.1.4.1941:=" + escapeFilter(userDN) + ")"
		entries, err := conn.Search(t.GroupsBase, filter, []string{"sAMAccountName"})
		if err != nil {
			return nil, err
		}
		return groupsFromEntries(entries)
	case "token_groups":
		entries, err := conn.Search(userDN, "(objectClass=*)", []string{"tokenGroups"})
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, ErrNotFound
		}
		var out []PrincipalRef
		for _, sid := range entries[0].Attributes["tokenGroups"] {
			found, err := conn.Search(t.GroupsBase, "(objectSid="+escapeFilter(sid)+")", []string{"sAMAccountName"})
			if err != nil {
				return nil, err
			}
			gs, err := groupsFromEntries(found)
			if err != nil {
				return nil, err
			}
			out = append(out, gs...)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unknown nesting strategy %q", t.Nesting)
	}
}

func groupsFromEntries(entries []Entry) ([]PrincipalRef, error) {
	var out []PrincipalRef
	for _, e := range entries {
		domain := domainFromDN(e.DN)
		sam := e.Attr("sAMAccountName")
		if domain == "" || sam == "" {
			return nil, fmt.Errorf("group entry %q: missing domain or sAMAccountName", e.DN)
		}
		out = append(out, PrincipalRef{Type: "group", Domain: domain, SAM: sam})
	}
	return out, nil
}

// FindComputer — объект компьютера по FQDN в тенанте.
func FindComputer(ctx context.Context, d Dialer, t TenantParams, fqdn string) (Computer, error) {
	conn, err := d.Dial(ctx, t)
	if err != nil {
		return Computer{}, fmt.Errorf("tenant %s: %w", t.Name, err)
	}
	defer conn.Close()
	filter := "(&" + t.ComputersFilter + "(dNSHostName=" + escapeFilter(strings.ToLower(fqdn)) + "))"
	entries, err := conn.Search(t.ComputersBase, filter, []string{"dNSHostName", "operatingSystem"})
	if err != nil {
		return Computer{}, err
	}
	if len(entries) == 0 {
		return Computer{}, ErrNotFound
	}
	if len(entries) > 1 {
		return Computer{}, fmt.Errorf("ambiguous computer %q: %d entries", fqdn, len(entries))
	}
	return Computer{DN: entries[0].DN, FQDN: strings.ToLower(entries[0].Attr("dNSHostName")), OS: entries[0].Attr("operatingSystem"), Tenant: t.Name}, nil
}

// ReadUserAttribute — значение атрибута объекта пользователя (FR-04).
func ReadUserAttribute(ctx context.Context, d Dialer, t TenantParams, userDN, attr string) (string, error) {
	conn, err := d.Dial(ctx, t)
	if err != nil {
		return "", fmt.Errorf("tenant %s: %w", t.Name, err)
	}
	defer conn.Close()
	entries, err := conn.Search(userDN, "(objectClass=*)", []string{attr})
	if err != nil {
		return "", err
	}
	if len(entries) == 0 {
		return "", ErrNotFound
	}
	return entries[0].Attr(attr), nil
}

// PrincipalExists — существование группы/учётки (домен + sAMAccountName)
// хотя бы в одном тенанте; ошибка соединения возвращается, а не «не найдено».
func PrincipalExists(ctx context.Context, d Dialer, tenants []TenantParams, p PrincipalRef) (bool, error) {
	base := func(t TenantParams) string {
		if p.Type == "user" {
			return t.UsersBase
		}
		return t.GroupsBase
	}
	var lastErr error
	for _, t := range tenants {
		conn, err := d.Dial(ctx, t)
		if err != nil {
			lastErr = fmt.Errorf("tenant %s: %w", t.Name, err)
			continue
		}
		entries, err := conn.Search(base(t), "(sAMAccountName="+escapeFilter(p.SAM)+")", []string{"sAMAccountName"})
		conn.Close()
		if err != nil {
			lastErr = err
			continue
		}
		for _, e := range entries {
			if strings.EqualFold(domainFromDN(e.DN), p.Domain) {
				return true, nil
			}
		}
	}
	if lastErr != nil {
		return false, lastErr
	}
	return false, nil
}

// ListComputers — список компьютеров по тенантам; недоступность тенанта —
// явная ошибка по нему, остальные отвечают (AC-FR15-1).
func ListComputers(ctx context.Context, d Dialer, tenants []TenantParams) ([]Computer, []TenantError) {
	var out []Computer
	var errs []TenantError
	for _, t := range tenants {
		conn, err := d.Dial(ctx, t)
		if err != nil {
			errs = append(errs, TenantError{Tenant: t.Name, Err: err})
			continue
		}
		entries, err := conn.Search(t.ComputersBase, t.ComputersFilter, []string{"dNSHostName", "operatingSystem"})
		conn.Close()
		if err != nil {
			errs = append(errs, TenantError{Tenant: t.Name, Err: err})
			continue
		}
		for _, e := range entries {
			out = append(out, Computer{DN: e.DN, FQDN: strings.ToLower(e.Attr("dNSHostName")), OS: e.Attr("operatingSystem"), Tenant: t.Name})
		}
	}
	return out, errs
}

func domainFromDN(dn string) string {
	var parts []string
	for _, comp := range strings.Split(dn, ",") {
		comp = strings.TrimSpace(comp)
		if len(comp) > 3 && strings.EqualFold(comp[:3], "dc=") {
			parts = append(parts, strings.ToLower(comp[3:]))
		}
	}
	return strings.Join(parts, ".")
}

// escapeFilter — RFC 4515: экранирование специальных символов значения фильтра.
func escapeFilter(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch r {
		case '\\', '*', '(', ')', '\x00':
			fmt.Fprintf(&b, "\\%02x", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
