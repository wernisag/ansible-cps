// Package authz — единственная точка решений о правах (docs/04 §3):
// чистые функции без I/O и внутренних зависимостей (docs/02).
// Доступ к ПО — FR-03/ADR-0012, нераскрытие — FR-20, роли — FR-21/ADR-0013.
package authz

import (
	"sort"
	"strings"
)

type PrincipalRef struct {
	Type   string // group | user
	Domain string // DNS-имя в нижнем регистре (A-01)
	SAM    string
}

func (p PrincipalRef) key() string {
	return p.Type + "/" + strings.ToLower(p.Domain) + "/" + strings.ToLower(p.SAM)
}

type Subject struct {
	SID         string
	User        PrincipalRef
	Groups      []PrincipalRef // уже развёрнуты directory (вложенность учтена)
	GroupsKnown bool           // false = AD недоступен → fail-closed
}

type SoftwareRef struct {
	ID         string
	Categories []string
}

type CategoryRef struct {
	ID string
}

type GrantRef struct {
	ID         string
	Principal  PrincipalRef
	Categories []string
	Software   []string
}

type CatalogView struct {
	Software   []SoftwareRef
	Categories []CategoryRef
	Grants     []GrantRef
}

// Ground — основание доступа для evidence: группа/учётка → grant → категория/приложение.
type Ground struct {
	GrantID     string
	Principal   PrincipalRef
	ViaCategory string // "" = grant напрямую на приложение
}

type Access struct {
	Visible []string // отсортировано, без дублей (AC-FR03-8)
	Grounds map[string][]Ground
}

type Deny struct {
	Reason string
}

func (d Deny) Error() string { return "deny: " + d.Reason }

// SoftwareAccess вычисляет доступные приложения объединением по всем grants
// субъекта (AC-FR03-1…11). Кэша нет: каждый вызов — новое решение (AC-FR03-3/9).
func SoftwareAccess(s Subject, c CatalogView) (Access, error) {
	if !s.GroupsKnown {
		return Access{}, Deny{Reason: "directory_unavailable"}
	}
	member := map[string]bool{s.User.key(): true}
	for _, g := range s.Groups {
		member[g.key()] = true
	}
	swByID := map[string]SoftwareRef{}
	for _, sw := range c.Software {
		swByID[sw.ID] = sw
	}
	grounds := map[string][]Ground{}
	seen := map[string]map[string]bool{}
	add := func(swID string, g Ground) {
		if _, ok := swByID[swID]; !ok {
			return
		}
		k := g.GrantID + "|" + g.ViaCategory
		if seen[swID] == nil {
			seen[swID] = map[string]bool{}
		}
		if seen[swID][k] {
			return
		}
		seen[swID][k] = true
		grounds[swID] = append(grounds[swID], g)
	}
	for _, gr := range c.Grants {
		if !member[gr.Principal.key()] {
			continue
		}
		for _, id := range gr.Software {
			add(id, Ground{GrantID: gr.ID, Principal: gr.Principal})
		}
		for _, cat := range gr.Categories {
			for _, sw := range c.Software {
				if containsStr(sw.Categories, cat) {
					add(sw.ID, Ground{GrantID: gr.ID, Principal: gr.Principal, ViaCategory: cat})
				}
			}
		}
	}
	visible := make([]string, 0, len(grounds))
	for id := range grounds {
		visible = append(visible, id)
	}
	sort.Strings(visible)
	return Access{Visible: visible, Grounds: grounds}, nil
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
