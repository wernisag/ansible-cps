package authz

import "strings"

type Scope struct {
	System bool
	DN     string
}

// normalizeDN — защитная нормализация (общий набор кейсов: testdata/dn-cases.yaml;
// владелец эталона — config.NormalizeDN, дублирование минимально и проверяется тестами).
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

// Contains: объект в области, если DN равен области или является её потомком
// по границе компонента (A-15).
func (s Scope) Contains(objectDN string) bool {
	if s.System {
		return true
	}
	scope := normalizeDN(s.DN)
	obj := normalizeDN(objectDN)
	if scope == "" || obj == "" {
		return false
	}
	return obj == scope || strings.HasSuffix(obj, ","+scope)
}

func principalEqual(a, b PrincipalRef) bool {
	return a.Type == b.Type && strings.EqualFold(a.Domain, b.Domain) && strings.EqualFold(a.SAM, b.SAM)
}

func subjectMatches(s Subject, p PrincipalRef) bool {
	if p.Type == "user" {
		return principalEqual(s.User, p)
	}
	for _, g := range s.Groups {
		if principalEqual(g, p) {
			return true
		}
	}
	return false
}
