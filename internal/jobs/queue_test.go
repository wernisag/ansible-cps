package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
	"github.com/wernisag/ansible-cps/internal/jobs"
)

func runQueueTests(t *testing.T, store evidence.Store, proj jobs.Projection, queue jobs.Queue) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

	// подготовим running job с running-хостом
	for _, ev := range []evidence.NewEvent{
		jobEv("q", "", "planned", ""), jobEv("q", "planned", "queued", ""), jobEv("q", "queued", "running", ""),
		hostEv("q", "h1", "", "pending", ""), hostEv("q", "h1", "pending", "running", ""),
	} {
		if err := jobs.Record(ctx, store, proj, "q", ev); err != nil {
			t.Fatal(err)
		}
	}
	if err := queue.Enqueue(ctx, "q", t0); err != nil {
		t.Fatal(err)
	}
	id, ok, err := queue.Claim(ctx, "w1", t0)
	if err != nil || !ok || id != "q" {
		t.Fatalf("claim: %q %v %v", id, ok, err)
	}
	// второй claim пуст
	if _, ok, err := queue.Claim(ctx, "w2", t0); err != nil || ok {
		t.Fatalf("second claim must be empty: %v %v", ok, err)
	}
	if err := queue.Heartbeat(ctx, "q", "w1", t0); err != nil {
		t.Fatal(err)
	}

	// просроченный heartbeat → unknown(executor_lost)
	// AC: AC-FS-19
	timeout := 60 * time.Second
	if err := jobs.Reap(ctx, store, proj, queue, timeout, t0.Add(30*time.Second)); err != nil {
		t.Fatal(err)
	}
	st, err := proj.Read(ctx, "q")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != jobs.JobRunning {
		t.Fatalf("early reap must not change job: %s", st.Status)
	}
	if err := jobs.Reap(ctx, store, proj, queue, timeout, t0.Add(120*time.Second)); err != nil {
		t.Fatal(err)
	}
	st2, err := proj.Read(ctx, "q")
	if err != nil {
		t.Fatal(err)
	}
	if st2.Status != jobs.JobUnknown || st2.Reason != jobs.ReasonExecutorLost {
		t.Fatalf("reaped job: %s %s", st2.Status, st2.Reason)
	}
	if len(st2.Hosts) != 1 || st2.Hosts[0].Status != jobs.HostUnknown || st2.Hosts[0].Reason != jobs.ReasonExecutorLost {
		t.Fatalf("reaped host: %+v", st2.Hosts)
	}
	// очередь очищена
	exp, err := queue.Expired(ctx, t0.Add(200*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(exp) != 0 {
		t.Fatalf("queue must be cleared: %v", exp)
	}
}

func TestQueueMem(t *testing.T) {
	runQueueTests(t, evidence.NewMemStore(), jobs.NewMemProjection(), jobs.NewMemQueue())
}

// AC: AC-FS-19
func TestQueuePG(t *testing.T) {
	pool := pgtest.Setup(t)
	runQueueTests(t, pgstore.New(pool), jobs.PGProjection{Pool: pool}, jobs.PGQueue{Pool: pool})
}
