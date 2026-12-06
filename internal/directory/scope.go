package directory

import "strings"

type TenantScope struct {
	Name string
	DN   string // нормализованный DN области (domain/forest приводятся к DC=)
}

func normalizeDN(dn string) string {
	parts := strings.Split(dn, ",")
	var out []string
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" {
			return ""
		}
		out = append(out, p)
	}
	return strings.Join(out, ",")
}

func dnWithin(objectDN, scopeDN string) bool {
	obj, scope := normalizeDN(objectDN), normalizeDN(scopeDN)
	if obj == "" || scope == "" {
		return false
	}
	return obj == scope || strings.HasSuffix(obj, ","+scope)
}

// Attribute — принадлежность объекта тенанту: самый вложенный scope,
// содержащий DN (AC-FR15-6). ok=false → вызывающий мапит в tenant_unknown
// (AC-FR15-4/5). Чистая функция; совпадающие области отсекает config.Validate.
func Attribute(objectDN string, scopes []TenantScope) (string, bool) {
	best := ""
	bestLen := -1
	for _, s := range scopes {
		if !dnWithin(objectDN, s.DN) {
			continue
		}
		n := len(normalizeDN(s.DN))
		if n > bestLen {
			best, bestLen = s.Name, n
		}
	}
	return best, bestLen >= 0
}
