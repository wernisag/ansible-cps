package cpscli

import (
	"github.com/wernisag/ansible-cps/internal/authz"
	"github.com/wernisag/ansible-cps/internal/catalog"
)

// CatalogView — маппинг записей каталога во вход authz (граница вызова;
// владелец схемы — catalog, владелец расчёта — authz, docs/02).
func CatalogView(s catalog.Set) authz.CatalogView {
	v := authz.CatalogView{}
	for _, sw := range s.Software {
		v.Software = append(v.Software, authz.SoftwareRef{ID: sw.ID, Categories: sw.Categories})
	}
	for _, c := range s.Categories {
		v.Categories = append(v.Categories, authz.CategoryRef{ID: c.ID})
	}
	for _, g := range s.Grants {
		v.Grants = append(v.Grants, authz.GrantRef{
			ID:         g.ID,
			Principal:  authz.PrincipalRef{Type: g.Principal.Type, Domain: g.Principal.Domain, SAM: g.Principal.SAM},
			Categories: g.Categories,
			Software:   g.Software,
		})
	}
	return v
}
