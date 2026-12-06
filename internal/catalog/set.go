package catalog

import "fmt"

// Set — набор записей каталога для валидации (хранение — M2).
type Set struct {
	Software   []Software
	Categories []Category
	Grants     []Grant
}

type Problem struct {
	Kind  string // duplicate_id | ref_missing
	ID    string
	Field string
	Ref   string
}

func (p Problem) String() string {
	if p.Kind == "duplicate_id" {
		return fmt.Sprintf("%s: duplicate id %q", p.Field, p.ID)
	}
	return fmt.Sprintf("%s: %s references missing %q", p.ID, p.Field, p.Ref)
}

// ValidateSet — ссылочная целостность (AC-FR02-6) и уникальность id.
func ValidateSet(s Set) []Problem {
	var problems []Problem
	catIDs := map[string]bool{}
	for _, c := range s.Categories {
		if catIDs[c.ID] {
			problems = append(problems, Problem{Kind: "duplicate_id", ID: c.ID, Field: "category.id"})
		}
		catIDs[c.ID] = true
	}
	swIDs := map[string]bool{}
	for _, sw := range s.Software {
		if swIDs[sw.ID] {
			problems = append(problems, Problem{Kind: "duplicate_id", ID: sw.ID, Field: "software.id"})
		}
		swIDs[sw.ID] = true
		for _, cat := range sw.Categories {
			if !catIDs[cat] {
				problems = append(problems, Problem{Kind: "ref_missing", ID: sw.ID, Field: "software.categories", Ref: cat})
			}
		}
	}
	grantIDs := map[string]bool{}
	for _, g := range s.Grants {
		if grantIDs[g.ID] {
			problems = append(problems, Problem{Kind: "duplicate_id", ID: g.ID, Field: "grant.id"})
		}
		grantIDs[g.ID] = true
		for _, cat := range g.Categories {
			if !catIDs[cat] {
				problems = append(problems, Problem{Kind: "ref_missing", ID: g.ID, Field: "grant.categories", Ref: cat})
			}
		}
		for _, sw := range g.Software {
			if !swIDs[sw] {
				problems = append(problems, Problem{Kind: "ref_missing", ID: g.ID, Field: "grant.software", Ref: sw})
			}
		}
	}
	return problems
}

type GroupStatus int

const (
	GroupExists GroupStatus = iota
	GroupNotFound
	GroupUnknown
)

type GroupWarning struct {
	GrantID string
	Domain  string
	SAM     string
	Status  GroupStatus // GroupNotFound | GroupUnknown
}

// CheckGroups — существование групп grants в AD (AC-FR02-4): NotFound →
// предупреждение group_not_found (доступ никому не выдаёт); невозможность
// проверки → GroupUnknown, а не «группа найдена». Учётные записи не проверяются.
func CheckGroups(s Set, resolve func(domain, sam string) GroupStatus) []GroupWarning {
	var warnings []GroupWarning
	for _, g := range s.Grants {
		if g.Principal.Type != "group" {
			continue
		}
		switch st := resolve(g.Principal.Domain, g.Principal.SAM); st {
		case GroupExists:
		case GroupNotFound, GroupUnknown:
			warnings = append(warnings, GroupWarning{GrantID: g.ID, Domain: g.Principal.Domain, SAM: g.Principal.SAM, Status: st})
		}
	}
	return warnings
}
