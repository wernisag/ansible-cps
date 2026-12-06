package authz

import (
	"sort"
	"strings"
)

type Role string

const (
	RoleNone   Role = ""
	RoleViewer Role = "Viewer"
	RoleEditor Role = "Editor"
	RoleAdmin  Role = "Admin"
)

type Filter struct {
	Search   string // подстрока id, без учёта регистра
	Category string
}

// NotFoundPublic — единственное публичное представление отказа lookup:
// идентично для недоступного и несуществующего (AC-FR20-2). Причина —
// только в EvidenceReason (для evidence), в публичный ответ не попадает.
type NotFoundPublic struct {
	Code string `json:"code"`
}

var notFoundPublic = NotFoundPublic{Code: "not_found"}

type Lookup struct {
	Found          bool
	Item           SoftwareRef
	Public         any    // сериализуется в ответ: Item при Found, иначе notFoundPublic
	EvidenceReason string // no_access | not_found | "" — только для evidence
}

func visibleSet(s Subject, c CatalogView, r Role) (map[string]bool, error) {
	if !s.GroupsKnown {
		return nil, Deny{Reason: "directory_unavailable"}
	}
	set := map[string]bool{}
	if r != RoleNone {
		for _, sw := range c.Software {
			set[sw.ID] = true
		}
		return set, nil
	}
	a, err := SoftwareAccess(s, c)
	if err != nil {
		return nil, err
	}
	for _, id := range a.Visible {
		set[id] = true
	}
	return set, nil
}

// ListSoftware — список/поиск/фильтр только по доступному (AC-FR20-1);
// роли Viewer/Editor/Admin видят весь каталог (AC-FR20-6).
func ListSoftware(s Subject, c CatalogView, r Role, q Filter) ([]SoftwareRef, error) {
	set, err := visibleSet(s, c, r)
	if err != nil {
		return nil, err
	}
	var out []SoftwareRef
	for _, sw := range c.Software {
		if !set[sw.ID] {
			continue
		}
		if q.Search != "" && !strings.Contains(strings.ToLower(sw.ID), strings.ToLower(q.Search)) {
			continue
		}
		if q.Category != "" && !containsStr(sw.Categories, q.Category) {
			continue
		}
		out = append(out, sw)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// CountSoftware считается из того же множества, что и список (AC-FR20-1).
func CountSoftware(s Subject, c CatalogView, r Role, q Filter) (int, error) {
	list, err := ListSoftware(s, c, r, q)
	if err != nil {
		return 0, err
	}
	return len(list), nil
}

// ListCategories — только категории доступных приложений (AC-FR20-3).
func ListCategories(s Subject, c CatalogView, r Role) ([]CategoryRef, error) {
	set, err := visibleSet(s, c, r)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []CategoryRef
	for _, sw := range c.Software {
		if !set[sw.ID] {
			continue
		}
		for _, cat := range sw.Categories {
			if !seen[cat] {
				seen[cat] = true
				out = append(out, CategoryRef{ID: cat})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// LookupSoftware: недоступное и несуществующее неразличимы публично (AC-FR20-2).
func LookupSoftware(s Subject, c CatalogView, r Role, id string) (Lookup, error) {
	set, err := visibleSet(s, c, r)
	if err != nil {
		return Lookup{}, err
	}
	var item SoftwareRef
	exists := false
	for _, sw := range c.Software {
		if sw.ID == id {
			item, exists = sw, true
			break
		}
	}
	switch {
	case exists && set[id]:
		return Lookup{Found: true, Item: item, Public: item}, nil
	case exists:
		return Lookup{Found: false, Public: notFoundPublic, EvidenceReason: "no_access"}, nil
	default:
		return Lookup{Found: false, Public: notFoundPublic, EvidenceReason: "not_found"}, nil
	}
}
