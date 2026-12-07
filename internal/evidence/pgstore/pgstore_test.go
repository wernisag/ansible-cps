package pgstore_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
)

func TestPGAppendReadChain(t *testing.T) {
	pool := pgtest.Setup(t)
	ctx := context.Background()
	s := pgstore.New(pool)
	e1, err := s.Append(ctx, evidence.NewEvent{Stream: "job:1", Type: evidence.JobStateChanged, Actor: evidence.Actor{Kind: "system"}, Data: evidence.JobStateData{From: "", To: "planned"}})
	if err != nil {
		t.Fatal(err)
	}
	e2, err := s.Append(ctx, evidence.NewEvent{Stream: "job:1", Type: evidence.JobStateChanged, Actor: evidence.Actor{Kind: "system"}, Data: evidence.JobStateData{From: "planned", To: "queued"}})
	if err != nil {
		t.Fatal(err)
	}
	if e1.Seq != 1 || e2.Seq != 2 || e2.PrevHash != e1.Hash {
		t.Fatalf("chain: %+v %+v", e1, e2)
	}
	evs, err := s.Read(ctx, "job:1")
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 {
		t.Fatalf("read %d", len(evs))
	}
	var d evidence.JobStateData
	if err := json.Unmarshal(evs[1].Data, &d); err != nil || d.To != "queued" {
		t.Fatalf("data roundtrip: %+v %v", d, err)
	}
}

func TestPGAppendOnly(t *testing.T) {
	pool := pgtest.Setup(t)
	ctx := context.Background()
	s := pgstore.New(pool)
	if _, err := s.Append(ctx, evidence.NewEvent{Stream: "job:1", Type: evidence.JobStateChanged, Data: evidence.JobStateData{To: "planned"}}); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		`UPDATE evidence SET hash='x'`,
		`DELETE FROM evidence`,
		`TRUNCATE evidence`,
	} {
		if _, err := pool.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Fatalf("%q must be rejected by trigger: %v", sql, err)
		}
	}
}

func TestMigrateIdempotent(t *testing.T) {
	pool := pgtest.Setup(t)
	if err := pgstore.Migrate(context.Background(), pool); err != nil {
		t.Fatalf("second migrate must be idempotent: %v", err)
	}
}
