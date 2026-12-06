package authz

// Binding — привязка роли (FR-21): роль + субъект + область.
type Binding struct {
	Role    Role
	Subject PrincipalRef
	Scope   Scope
}

type Decision struct {
	Allow  bool
	Reason string // forbidden | out_of_scope | directory_unavailable | protected_principal
	Basis  *Binding
}

func deny(reason string) Decision { return Decision{Allow: false, Reason: reason} }

// DecideRole — эффективные права на момент запроса, без кэша (AC-FR21-5).
// targetDNs — объекты действия; для PermSelf/PermAny область не проверяется.
func DecideRole(s Subject, bindings []Binding, isProtectedAdmin bool, a Action, targetDNs []string) Decision {
	if !s.GroupsKnown {
		return deny("directory_unavailable")
	}
	row, ok := MatrixLookup(a)
	if !ok {
		return deny("forbidden")
	}
	// Self-действия (своё ПО на свой хост, своя история) доступны любому
	// аутентифицированному субъекту без привязок (строки 1–2 матрицы).
	if row.Perms[RoleNone] == PermSelf {
		return Decision{Allow: true}
	}
	effective := bindings
	if isProtectedAdmin {
		effective = append([]Binding{{Role: RoleAdmin, Subject: s.User, Scope: Scope{System: true}}}, bindings...)
	}
	scopeFailed := false
	for i := range effective {
		b := &effective[i]
		if !subjectMatches(s, b.Subject) {
			continue
		}
		switch row.Perms[b.Role] {
		case PermSelf, PermAny:
			return Decision{Allow: true, Basis: b}
		case PermInScope:
			allIn := true
			for _, dn := range targetDNs {
				if !b.Scope.Contains(dn) {
					allIn = false
					break
				}
			}
			if allIn {
				return Decision{Allow: true, Basis: b}
			}
			scopeFailed = true
		case PermOutOfPortal:
			// изменение настроек в портале недоступно ни одной роли (OQ-32)
			return deny("forbidden")
		case PermNone:
			continue
		}
	}
	if scopeFailed {
		return deny("out_of_scope")
	}
	return deny("forbidden")
}

// DecideBindingChange — делегирование (AC-FR21-4): Admin меняет привязки
// только внутри своей области; не свою привязку, дающую ему Admin;
// не защищённого администратора. actorBasis — привязка, дающая актёру Admin.
func DecideBindingChange(actor Subject, actorBasis Binding, op string, target Binding, targetIsProtected bool) Decision {
	if !actor.GroupsKnown {
		return deny("directory_unavailable")
	}
	if actorBasis.Role != RoleAdmin {
		return deny("forbidden")
	}
	if targetIsProtected {
		return deny("protected_principal")
	}
	if op != "create" && op != "update" && op != "delete" {
		return deny("forbidden")
	}
	// собственная привязка: субъект совпадает с актёром и даёт ему Admin
	if target.Role == RoleAdmin && subjectMatches(actor, target.Subject) {
		return deny("forbidden")
	}
	if !actorBasis.Scope.System {
		if target.Scope.System || !actorBasis.Scope.Contains(target.Scope.DN) {
			return deny("out_of_scope")
		}
	}
	return Decision{Allow: true, Basis: &actorBasis}
}
