package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestCanonicalDeterministic(t *testing.T) {
	a := map[string]any{"b": 2, "a": map[string]any{"y": 1, "x": 2}}
	b := map[string]any{"a": map[string]any{"x": 2, "y": 1}, "b": 2}
	ca, err := Canonical(a)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := Canonical(b)
	if err != nil {
		t.Fatal(err)
	}
	if string(ca) != string(cb) {
		t.Fatalf("canonical must be order-independent: %s vs %s", ca, cb)
	}
	if string(ca) != `{"a":{"x":2,"y":1},"b":2}` {
		t.Fatalf("canonical form: %s", ca)
	}
}

func TestCanonicalNumberNoFloatDrift(t *testing.T) {
	c, err := Canonical(map[string]any{"n": json.Number("9007199254740993")})
	if err != nil {
		t.Fatal(err)
	}
	if string(c) != `{"n":9007199254740993}` {
		t.Fatalf("large integer must not drift: %s", c)
	}
}

func appendJob(t *testing.T, s Store, stream, from, to string) Event {
	t.Helper()
	e, err := s.Append(context.Background(), NewEvent{
		Stream: stream, Type: JobStateChanged, Actor: Actor{Kind: "system"},
		Data: JobStateData{From: from, To: to},
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestMemStoreChain(t *testing.T) {
	s := NewMemStore()
	ctx := context.Background()
	e1 := appendJob(t, s, "job:1", "", "planned")
	e2 := appendJob(t, s, "job:1", "planned", "queued")
	if e1.Seq != 1 || e2.Seq != 2 {
		t.Fatalf("seq: %d %d", e1.Seq, e2.Seq)
	}
	if e1.PrevHash != "" {
		t.Fatal("genesis prev_hash must be empty")
	}
	if e2.PrevHash != e1.Hash {
		t.Fatal("prev_hash must chain")
	}
	evs, err := s.Read(ctx, "job:1")
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 {
		t.Fatalf("read: %d", len(evs))
	}
	// другой поток — независимая цепочка
	o := appendJob(t, s, "job:2", "", "planned")
	if o.Seq != 1 || o.PrevHash != "" {
		t.Fatal("streams must have independent chains")
	}
}

// AC: AC-FS-20
func TestCorruptedChainDetected(t *testing.T) {
	s := NewMemStore()
	ctx := context.Background()
	appendJob(t, s, "job:1", "", "planned")
	appendJob(t, s, "job:1", "planned", "queued")
	// подмена hash в хранилище (эмуляция повреждения)
	s.mu.Lock()
	s.streams["job:1"][1].Hash = "tampered"
	s.mu.Unlock()
	_, err := s.Read(ctx, "job:1")
	if !errors.Is(err, ErrCorrupted) {
		t.Fatalf("corruption must be detected: %v", err)
	}
}

func TestRequiresChecked(t *testing.T) {
	s := NewMemStore()
	_, err := s.Append(context.Background(), NewEvent{
		Stream: "system", Type: AuthzDecision, Actor: Actor{Kind: "system"},
		Data: map[string]any{"allow": true},
	})
	if err == nil {
		t.Fatal("decision event without checked/not_checked must be rejected")
	}
	_, err = s.Append(context.Background(), NewEvent{
		Stream: "system", Type: AuthzDecision, Actor: Actor{Kind: "system"},
		Data: map[string]any{"allow": true}, Checked: []string{}, NotChecked: []NotChecked{},
	})
	if err != nil {
		t.Fatalf("empty (non-nil) checked/not_checked is a valid assertion: %v", err)
	}
}

func TestUnknownEventTypeRejected(t *testing.T) {
	s := NewMemStore()
	_, err := s.Append(context.Background(), NewEvent{Stream: "system", Type: "bogus.event", Data: map[string]any{}})
	if err == nil {
		t.Fatal("unknown event type must be rejected")
	}
}

func TestWithinRollback(t *testing.T) {
	s := NewMemStore()
	ctx := context.Background()
	appendJob(t, s, "job:1", "", "planned")
	err := s.Within(ctx, func(tx Tx) error {
		if _, err := tx.Append(ctx, NewEvent{Stream: "job:1", Type: JobStateChanged, Data: JobStateData{From: "planned", To: "queued"}}); err != nil {
			return err
		}
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	evs, err := s.Read(ctx, "job:1")
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 {
		t.Fatalf("failed tx must roll back: %d events", len(evs))
	}
}

func TestReplayFold(t *testing.T) {
	s := NewMemStore()
	ctx := context.Background()
	appendJob(t, s, "job:1", "", "planned")
	appendJob(t, s, "job:1", "planned", "queued")
	last, err := Replay(ctx, s, "job:1", func(evs []Event) (string, error) {
		var d JobStateData
		if err := json.Unmarshal(evs[len(evs)-1].Data, &d); err != nil {
			return "", err
		}
		return d.To, nil
	})
	if err != nil || last != "queued" {
		t.Fatalf("replay fold: %q %v", last, err)
	}
}
