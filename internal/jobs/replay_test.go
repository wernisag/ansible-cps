package jobs_test

import (
	"context"
	"math/rand"
	"testing"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
	"github.com/wernisag/ansible-cps/internal/jobs"
)

func jobEv(jobID, from, to, reason string) evidence.NewEvent {
	return evidence.NewEvent{Stream: "job:" + jobID, Type: evidence.JobStateChanged, Actor: evidence.Actor{Kind: "system"}, Data: evidence.JobStateData{From: from, To: to, Reason: reason}}
}

func hostEv(jobID, fqdn, from, to, reason string) evidence.NewEvent {
	return evidence.NewEvent{Stream: "job:" + jobID, Type: evidence.HostStateChanged, Actor: evidence.Actor{Kind: "system"}, Data: evidence.HostStateData{FQDN: fqdn, From: from, To: to, Reason: reason}}
}

func verifyEv(jobID, fqdn, result string) evidence.NewEvent {
	return evidence.NewEvent{Stream: "job:" + jobID, Type: evidence.VerifyResult, Actor: evidence.Actor{Kind: "system"}, Data: evidence.VerifyResultData{FQDN: fqdn, Method: "package_facts", Result: result}, Checked: []string{"package presence"}, NotChecked: []evidence.NotChecked{}}
}

func assertEqual(t *testing.T, ctx context.Context, store evidence.Store, proj jobs.Projection, jobID string) {
	t.Helper()
	replayed, err := jobs.ReplayJob(ctx, store, jobID)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	projected, err := proj.Read(ctx, jobID)
	if err != nil {
		t.Fatalf("projection read: %v", err)
	}
	rc, err := evidence.Canonical(replayed)
	if err != nil {
		t.Fatal(err)
	}
	pc, err := evidence.Canonical(projected)
	if err != nil {
		t.Fatal(err)
	}
	if string(rc) != string(pc) {
		t.Fatalf("Replay != projection:\n replay=%s\n proj  =%s", rc, pc)
	}
}

func runScenarios(t *testing.T, store evidence.Store, proj jobs.Projection) {
	ctx := context.Background()
	scenarios := map[string][]evidence.NewEvent{
		"success": {
			jobEv("s", "", "planned", ""), jobEv("s", "planned", "queued", ""), jobEv("s", "queued", "running", ""),
			hostEv("s", "h1", "", "pending", ""), hostEv("s", "h1", "pending", "running", ""), hostEv("s", "h1", "running", "changed", ""),
			verifyEv("s", "h1", "verified"), jobEv("s", "running", "succeeded", ""),
		},
		"partial": {
			jobEv("p", "", "planned", ""), jobEv("p", "planned", "queued", ""), jobEv("p", "queued", "running", ""),
			hostEv("p", "h1", "", "pending", ""), hostEv("p", "h1", "pending", "running", ""), hostEv("p", "h1", "running", "changed", ""), verifyEv("p", "h1", "verified"),
			hostEv("p", "h2", "", "pending", ""), hostEv("p", "h2", "pending", "running", ""), hostEv("p", "h2", "running", "failed", "unreachable"),
			jobEv("p", "running", "partial", ""),
		},
		"cancel_before_start": {
			jobEv("c", "", "planned", ""), jobEv("c", "planned", "queued", ""),
			hostEv("c", "h1", "", "pending", ""), hostEv("c", "h1", "pending", "cancelled", ""),
			jobEv("c", "queued", "cancelled", ""),
		},
		"executor_lost": {
			jobEv("e", "", "planned", ""), jobEv("e", "planned", "queued", ""), jobEv("e", "queued", "running", ""),
			hostEv("e", "h1", "", "pending", ""), hostEv("e", "h1", "pending", "running", ""),
			hostEv("e", "h1", "running", "unknown", "executor_lost"), jobEv("e", "running", "unknown", "executor_lost"),
		},
	}
	for name, evs := range scenarios {
		t.Run(name, func(t *testing.T) {
			jobID := evs[0].Stream[len("job:"):]
			for _, ev := range evs {
				if err := jobs.Record(ctx, store, proj, jobID, ev); err != nil {
					t.Fatalf("record: %v", err)
				}
				assertEqual(t, ctx, store, proj, jobID)
			}
		})
	}
}

// AC: AC-FR10-2
func TestReplayEqualsProjectionMem(t *testing.T) {
	store := evidence.NewMemStore()
	proj := jobs.NewMemProjection()
	runScenarios(t, store, proj)
}

// AC: AC-FR10-2
func TestReplayEqualsProjectionPG(t *testing.T) {
	pool := pgtest.Setup(t)
	store := pgstore.New(pool)
	proj := jobs.PGProjection{Pool: pool}
	runScenarios(t, store, proj)
}

// AC: AC-FR10-2
func TestReplayEqualsProjectionRandomWalk(t *testing.T) {
	store := evidence.NewMemStore()
	proj := jobs.NewMemProjection()
	ctx := context.Background()
	rng := rand.New(rand.NewSource(42))
	jobID := "rnd"
	if err := jobs.Record(ctx, store, proj, jobID, jobEv(jobID, "", "planned", "")); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Record(ctx, store, proj, jobID, jobEv(jobID, "planned", "queued", "")); err != nil {
		t.Fatal(err)
	}
	if err := jobs.Record(ctx, store, proj, jobID, jobEv(jobID, "queued", "running", "")); err != nil {
		t.Fatal(err)
	}
	hosts := []string{"h1", "h2", "h3"}
	for _, h := range hosts {
		if err := jobs.Record(ctx, store, proj, jobID, hostEv(jobID, h, "", "pending", "")); err != nil {
			t.Fatal(err)
		}
		if err := jobs.Record(ctx, store, proj, jobID, hostEv(jobID, h, "pending", "running", "")); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range hosts {
		switch rng.Intn(3) {
		case 0:
			if err := jobs.Record(ctx, store, proj, jobID, hostEv(jobID, h, "running", "changed", "")); err != nil {
				t.Fatal(err)
			}
			if err := jobs.Record(ctx, store, proj, jobID, verifyEv(jobID, h, "verified")); err != nil {
				t.Fatal(err)
			}
		case 1:
			if err := jobs.Record(ctx, store, proj, jobID, hostEv(jobID, h, "running", "failed", "unreachable")); err != nil {
				t.Fatal(err)
			}
		case 2:
			if err := jobs.Record(ctx, store, proj, jobID, hostEv(jobID, h, "running", "unknown", "connection_lost_mid_install")); err != nil {
				t.Fatal(err)
			}
		}
		assertEqual(t, ctx, store, proj, jobID)
	}
}
