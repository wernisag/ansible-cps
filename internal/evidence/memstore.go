package evidence

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// BuildEvent — общая подготовка события (seq, prev_hash, hash, валидация).
func BuildEvent(last []Event, e NewEvent, now time.Time, id string) (Event, error) {
	if !e.Type.Valid() {
		return Event{}, fmt.Errorf("unknown event type %q", e.Type)
	}
	if e.Stream == "" {
		return Event{}, fmt.Errorf("event stream is required")
	}
	if e.Type.RequiresChecked() && (e.Checked == nil || e.NotChecked == nil) {
		return Event{}, fmt.Errorf("event %s requires checked and not_checked (nil ≠ empty)", e.Type)
	}
	data, err := json.Marshal(e.Data)
	if err != nil {
		return Event{}, fmt.Errorf("marshal data: %w", err)
	}
	at := e.At
	if at.IsZero() {
		at = now
	}
	// PostgreSQL timestamptz хранит микросекунды: нормализуем до записи хэша,
	// чтобы Append и Read давали идентичный канонический JSON.
	at = at.UTC().Truncate(time.Microsecond)
	if id == "" {
		id = ulid.Make().String()
	}
	prev := ""
	if len(last) > 0 {
		prev = last[len(last)-1].Hash
	}
	ev := Event{
		EventID:    id,
		Stream:     e.Stream,
		Seq:        int64(len(last) + 1),
		At:         at,
		Type:       e.Type,
		Actor:      e.Actor,
		Data:       data,
		Basis:      e.Basis,
		Checked:    e.Checked,
		NotChecked: e.NotChecked,
		PrevHash:   prev,
	}
	h, err := ComputeHash(ev)
	if err != nil {
		return Event{}, err
	}
	ev.Hash = h
	return ev, nil
}

// MemStore — in-memory реализация для unit/property-тестов без PostgreSQL.
type MemStore struct {
	mu      sync.Mutex
	streams map[string][]Event
	now     func() time.Time
}

func NewMemStore() *MemStore {
	return &MemStore{streams: map[string][]Event{}, now: time.Now}
}

func (m *MemStore) Append(ctx context.Context, e NewEvent) (Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ev, err := BuildEvent(m.streams[e.Stream], e, m.now(), "")
	if err != nil {
		return Event{}, err
	}
	m.streams[e.Stream] = append(m.streams[e.Stream], ev)
	return ev, nil
}

func (m *MemStore) Read(ctx context.Context, stream string) ([]Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	evs := m.streams[stream]
	if err := VerifyChain(evs); err != nil {
		return nil, err
	}
	out := make([]Event, len(evs))
	copy(out, evs)
	return out, nil
}

func (m *MemStore) Within(ctx context.Context, fn func(Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	snapshot := make(map[string][]Event, len(m.streams))
	for k, v := range m.streams {
		cp := make([]Event, len(v))
		copy(cp, v)
		snapshot[k] = cp
	}
	tx := memTx{store: m}
	if err := fn(tx); err != nil {
		m.streams = snapshot
		return err
	}
	return nil
}

type memTx struct{ store *MemStore }

func (t memTx) Append(ctx context.Context, e NewEvent) (Event, error) {
	ev, err := BuildEvent(t.store.streams[e.Stream], e, t.store.now(), "")
	if err != nil {
		return Event{}, err
	}
	t.store.streams[e.Stream] = append(t.store.streams[e.Stream], ev)
	return ev, nil
}

func (t memTx) Read(ctx context.Context, stream string) ([]Event, error) {
	evs := t.store.streams[stream]
	if err := VerifyChain(evs); err != nil {
		return nil, err
	}
	out := make([]Event, len(evs))
	copy(out, evs)
	return out, nil
}
