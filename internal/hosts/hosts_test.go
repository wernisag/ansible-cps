package hosts_test

import (
	"context"
	"testing"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
	"github.com/wernisag/ansible-cps/internal/hosts"
)

type hostStore interface {
	Block(ctx context.Context, fqdn, reason, sourceEvent string) error
	Unblock(ctx context.Context, fqdn, by, comment string) error
	TrustKey(ctx context.Context, fqdn, fingerprint, by string) error
	ReadBlock(ctx context.Context, fqdn string) (hosts.BlockState, error)
	ReadKey(ctx context.Context, fqdn string) (hosts.KeyState, error)
	ReplayBlock(ctx context.Context, fqdn string) (hosts.BlockState, error)
	ReplayKey(ctx context.Context, fqdn string) (hosts.KeyState, error)
}

func runTests(t *testing.T, s hostStore) {
	ctx := context.Background()
	fqdn := "ws01.corp.example.com"

	// не блокирующая причина отклоняется (FR-12)
	if err := s.Block(ctx, fqdn, "unreachable", ""); err == nil {
		t.Fatal("unreachable must not block")
	}

	// блокировка и снятие восстанавливаются из evidence
	// AC: AC-FR12-4
	if err := s.Block(ctx, fqdn, "auth_failed", "evt-1"); err != nil {
		t.Fatal(err)
	}
	b, err := s.ReadBlock(ctx, fqdn)
	if err != nil || !b.Blocked || b.Reason != "auth_failed" {
		t.Fatalf("blocked projection: %+v %v", b, err)
	}
	rb, err := s.ReplayBlock(ctx, fqdn)
	if err != nil {
		t.Fatal(err)
	}
	bc, err := evidence.Canonical(b)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := evidence.Canonical(rb)
	if err != nil {
		t.Fatal(err)
	}
	if string(bc) != string(rc) {
		t.Fatalf("Replay != projection (block):\n%s\n%s", bc, rc)
	}

	if err := s.Unblock(ctx, fqdn, "admin", "resolved"); err != nil {
		t.Fatal(err)
	}
	b2, err := s.ReadBlock(ctx, fqdn)
	if err != nil || b2.Blocked {
		t.Fatalf("unblocked projection: %+v %v", b2, err)
	}
	rb2, err := s.ReplayBlock(ctx, fqdn)
	if err != nil || rb2.Blocked {
		t.Fatalf("unblocked replay: %+v %v", rb2, err)
	}

	// доверие ключу
	if err := s.TrustKey(ctx, fqdn, "SHA256:abc", "auto"); err != nil {
		t.Fatal(err)
	}
	k, err := s.ReadKey(ctx, fqdn)
	if err != nil || !k.Trusted || k.Fingerprint != "SHA256:abc" {
		t.Fatalf("key projection: %+v %v", k, err)
	}
	rk, err := s.ReplayKey(ctx, fqdn)
	if err != nil {
		t.Fatal(err)
	}
	kc, err := evidence.Canonical(k)
	if err != nil {
		t.Fatal(err)
	}
	rkc, err := evidence.Canonical(rk)
	if err != nil {
		t.Fatal(err)
	}
	if string(kc) != string(rkc) {
		t.Fatalf("Replay != projection (key):\n%s\n%s", kc, rkc)
	}
}

func TestHostsMem(t *testing.T) {
	runTests(t, hosts.NewMemStore())
}

// AC: AC-FR12-4
func TestHostsPG(t *testing.T) {
	pool := pgtest.Setup(t)
	runTests(t, hosts.NewPGStore(pgstore.New(pool)))
}
