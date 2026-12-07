// Package rbac — привязки ролей и защищённый администратор (ADR-0013).
// Хранение — проекция evidence (rbac.binding_changed, rbac.bootstrap_admin_created).
// Зависит только от evidence (docs/02); тип привязки свой, маппинг в authz — на границе.
package rbac

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

var (
	ErrVersionConflict    = errors.New("rbac: version_conflict")
	ErrDuplicateID        = errors.New("rbac: duplicate id")
	ErrNotFound           = errors.New("rbac: binding not found")
	ErrBootstrapMismatch  = errors.New("rbac: bootstrap_admin_mismatch")
	ErrProtectedPrincipal = errors.New("rbac: protected_principal")
)

type PrincipalRef struct {
	Type   string `json:"type"`
	Domain string `json:"domain"`
	SAM    string `json:"sam"`
}

func (p PrincipalRef) equal(q PrincipalRef) bool {
	return p.Type == q.Type && strings.EqualFold(p.Domain, q.Domain) && strings.EqualFold(p.SAM, q.SAM)
}

type Scope struct {
	System bool   `json:"system"`
	DN     string `json:"dn,omitempty"`
}

type Binding struct {
	ID      string
	Role    string
	Subject PrincipalRef
	Scope   Scope
	Version int64
	Deleted bool
}

func bindingData(b Binding) (evidence.RBACBindingData, error) {
	subj, err := json.Marshal(b.Subject)
	if err != nil {
		return evidence.RBACBindingData{}, err
	}
	scope, err := json.Marshal(b.Scope)
	if err != nil {
		return evidence.RBACBindingData{}, err
	}
	return evidence.RBACBindingData{Role: b.Role, Subject: subj, Scope: scope}, nil
}

type backend interface {
	readBinding(ctx context.Context, id string) (Binding, bool, error)
	commitBinding(ctx context.Context, ev evidence.NewEvent, b Binding) error
	readSystem(ctx context.Context, key string) (json.RawMessage, bool, error)
	commitSystem(ctx context.Context, ev evidence.NewEvent, key string, value json.RawMessage) error
}

type store struct {
	b         backend
	protected PrincipalRef
}

func (s store) SaveBinding(ctx context.Context, b Binding, ifMatch int64) (Binding, error) {
	if b.Subject.equal(s.protected) {
		return Binding{}, ErrProtectedPrincipal
	}
	cur, exists, err := s.b.readBinding(ctx, b.ID)
	if err != nil {
		return Binding{}, err
	}
	if exists && cur.Deleted {
		exists = false
	}
	if !exists {
		if ifMatch != 0 {
			return Binding{}, ErrVersionConflict
		}
	} else {
		if ifMatch == 0 {
			return Binding{}, ErrDuplicateID
		}
		if ifMatch != cur.Version {
			return Binding{}, ErrVersionConflict
		}
	}
	rec := Binding{ID: b.ID, Role: b.Role, Subject: b.Subject, Scope: b.Scope, Version: cur.Version + 1}
	var before *evidence.RBACBindingData
	if exists {
		bd, err := bindingData(cur)
		if err != nil {
			return Binding{}, err
		}
		before = &bd
	}
	after, err := bindingData(rec)
	if err != nil {
		return Binding{}, err
	}
	ev := evidence.NewEvent{
		Stream: "rbac:" + b.ID, Type: evidence.RBACBindingChanged, Actor: evidence.Actor{Kind: "system"},
		Data: evidence.RBACBindingChangedData{Op: opFor(exists), Before: before, After: &after},
	}
	if err := s.b.commitBinding(ctx, ev, rec); err != nil {
		return Binding{}, err
	}
	return rec, nil
}

func opFor(exists bool) string {
	if exists {
		return "update"
	}
	return "create"
}

func (s store) DeleteBinding(ctx context.Context, id string, ifMatch int64) error {
	cur, exists, err := s.b.readBinding(ctx, id)
	if err != nil {
		return err
	}
	if !exists || cur.Deleted {
		return ErrNotFound
	}
	if cur.Subject.equal(s.protected) {
		return ErrProtectedPrincipal
	}
	if ifMatch != cur.Version {
		return ErrVersionConflict
	}
	rec := Binding{ID: cur.ID, Role: cur.Role, Subject: cur.Subject, Scope: cur.Scope, Version: cur.Version + 1, Deleted: true}
	before, err := bindingData(cur)
	if err != nil {
		return err
	}
	ev := evidence.NewEvent{
		Stream: "rbac:" + id, Type: evidence.RBACBindingChanged, Actor: evidence.Actor{Kind: "system"},
		Data: evidence.RBACBindingChangedData{Op: "delete", Before: &before},
	}
	return s.b.commitBinding(ctx, ev, rec)
}

func (s store) GetBinding(ctx context.Context, id string) (Binding, bool, error) {
	return s.b.readBinding(ctx, id)
}

// RecordDenied — событие rbac.denied (AC-FR21-10), поток system.
func RecordDenied(ctx context.Context, ev evidence.Store, actor evidence.Actor, action, role, reason string) error {
	_, err := ev.Append(ctx, evidence.NewEvent{
		Stream: "system", Type: evidence.RBACDenied, Actor: actor,
		Data: evidence.RBACDeniedData{Action: action, Role: role, Reason: reason},
	})
	return err
}

// EnsureBootstrap создаёт защищённого администратора при первой инсталляции;
// повторно — сверяет, несовпадение → отказ старта (AC-FR21-7, A-17).
func EnsureBootstrap(ctx context.Context, s store, admin PrincipalRef) error {
	raw, exists, err := s.b.readSystem(ctx, "bootstrap_admin")
	if err != nil {
		return err
	}
	if exists {
		var cur PrincipalRef
		if err := json.Unmarshal(raw, &cur); err != nil {
			return err
		}
		if !cur.equal(admin) {
			return ErrBootstrapMismatch
		}
		return nil
	}
	value, err := json.Marshal(admin)
	if err != nil {
		return err
	}
	ev := evidence.NewEvent{
		Stream: "system", Type: evidence.RBACBootstrapAdminCreated, Actor: evidence.Actor{Kind: "system"},
		Data: evidence.BootstrapAdminData{Domain: admin.Domain, SAM: admin.SAM},
	}
	return s.b.commitSystem(ctx, ev, "bootstrap_admin", value)
}

// ReplayBinding восстанавливает привязку из потока rbac:<id>.
func ReplayBinding(ctx context.Context, ev evidence.Store, id string) (Binding, error) {
	return evidence.Replay(ctx, ev, "rbac:"+id, func(evs []evidence.Event) (Binding, error) {
		var b Binding
		b.ID = id
		for _, e := range evs {
			if e.Type != evidence.RBACBindingChanged {
				continue
			}
			var d evidence.RBACBindingChangedData
			if err := json.Unmarshal(e.Data, &d); err != nil {
				return Binding{}, err
			}
			if d.Op == "delete" {
				b.Deleted = true
				b.Version++
				continue
			}
			if d.After == nil {
				continue
			}
			var subj PrincipalRef
			var scope Scope
			if err := json.Unmarshal(d.After.Subject, &subj); err != nil {
				return Binding{}, err
			}
			if err := json.Unmarshal(d.After.Scope, &scope); err != nil {
				return Binding{}, err
			}
			b.Role, b.Subject, b.Scope = d.After.Role, subj, scope
			b.Deleted = false
			b.Version++
		}
		return b, nil
	})
}
