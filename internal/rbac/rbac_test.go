package rbac_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
	"github.com/wernisag/ansible-cps/internal/rbac"
)

type rbacStore interface {
	SaveBinding(ctx context.Context, b rbac.Binding, ifMatch int64, protected rbac.PrincipalRef) (rbac.Binding, error)
	DeleteBinding(ctx context.Context, id string, ifMatch int64, protected rbac.PrincipalRef) error
	GetBinding(ctx context.Context, id string) (rbac.Binding, bool, error)
	EnsureBootstrap(ctx context.Context, admin rbac.PrincipalRef) error
	ReplayBinding(ctx context.Context, id string) (rbac.Binding, error)
	Evidence() evidence.Store
}

var protected = rbac.PrincipalRef{Type: "user", Domain: "corp.example.com", SAM: "cps-admin"}

func runTests(t *testing.T, s rbacStore) {
	ctx := context.Background()

	// bootstrap create / repeat / mismatch
	// AC: AC-FR21-7, AC-FS-37
	if err := s.EnsureBootstrap(ctx, protected); err != nil {
		t.Fatalf("bootstrap create: %v", err)
	}
	if err := s.EnsureBootstrap(ctx, protected); err != nil {
		t.Fatalf("bootstrap repeat same: %v", err)
	}
	err := s.EnsureBootstrap(ctx, rbac.PrincipalRef{Type: "user", Domain: "corp.example.com", SAM: "other"})
	if !errors.Is(err, rbac.ErrBootstrapMismatch) {
		t.Fatalf("bootstrap mismatch: %v", err)
	}

	// привязка роль+субъект+область roundtrip
	// AC: AC-FR21-2
	b := rbac.Binding{ID: "b1", Role: "Editor", Subject: rbac.PrincipalRef{Type: "group", Domain: "second.root.local", SAM: "org1-editors"}, Scope: rbac.Scope{DN: "ou=org1,dc=second,dc=root,dc=local"}}
	rec, err := s.SaveBinding(ctx, b, 0, protected)
	if err != nil || rec.Version != 1 {
		t.Fatalf("save binding: %+v %v", rec, err)
	}
	got, _, err := s.GetBinding(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := s.ReplayBinding(ctx, "b1")
	if err != nil {
		t.Fatal(err)
	}
	gc, err := evidence.Canonical(got)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := evidence.Canonical(rep)
	if err != nil {
		t.Fatal(err)
	}
	if string(gc) != string(rc) {
		t.Fatalf("Replay != projection:\n%s\n%s", gc, rc)
	}

	// rbac.binding_changed событие
	// AC: AC-FR21-10
	evs, err := s.Evidence().Read(ctx, "rbac:b1")
	if err != nil {
		t.Fatal(err)
	}
	var d evidence.RBACBindingChangedData
	if err := json.Unmarshal(evs[0].Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Op != "create" || d.After == nil || d.After.Role != "Editor" {
		t.Fatalf("binding_changed payload: %+v", d)
	}

	// защищённый администратор неприкосновенен
	// AC: AC-FR21-8, AC-FS-38
	_, err = s.SaveBinding(ctx, rbac.Binding{ID: "bp", Role: "Viewer", Subject: protected, Scope: rbac.Scope{System: true}}, 0, protected)
	if !errors.Is(err, rbac.ErrProtectedPrincipal) {
		t.Fatalf("binding protected subject: %v", err)
	}

	// rbac.denied событие
	// AC: AC-FR21-10
	if err := rbac.RecordDenied(ctx, s.Evidence(), evidence.Actor{Kind: "subject", SID: "S-1"}, "host_ops", "Viewer", "forbidden"); err != nil {
		t.Fatal(err)
	}
	sys, err := s.Evidence().Read(ctx, "system")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range sys {
		if e.Type == evidence.RBACDenied {
			found = true
		}
	}
	if !found {
		t.Fatal("rbac.denied event must be recorded")
	}

	// version conflict + delete tombstone
	if _, err := s.SaveBinding(ctx, b, 99, protected); !errors.Is(err, rbac.ErrVersionConflict) {
		t.Fatalf("version conflict: %v", err)
	}
	if err := s.DeleteBinding(ctx, "b1", 1, protected); err != nil {
		t.Fatalf("delete: %v", err)
	}
	rep2, err := s.ReplayBinding(ctx, "b1")
	if err != nil || !rep2.Deleted {
		t.Fatalf("delete tombstone replay: %+v %v", rep2, err)
	}
}

func TestRBACMem(t *testing.T) {
	runTests(t, rbac.NewMemStore())
}

func TestRBACPG(t *testing.T) {
	pool := pgtest.Setup(t)
	runTests(t, rbac.NewPGStore(pgstore.New(pool)))
}
