package catalog

import (
	"context"
	"sync"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

type MemStore struct {
	ev   *evidence.MemStore
	mu   sync.Mutex
	recs map[string]Record
}

func NewMemStore() *MemStore {
	return &MemStore{ev: evidence.NewMemStore(), recs: map[string]Record{}}
}

func (m *MemStore) Evidence() evidence.Store { return m.ev }

func key(kind, id string) string { return kind + "/" + id }

func (m *MemStore) read(ctx context.Context, kind, id string) (Record, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recs[key(kind, id)]
	return r, ok, nil
}

func (m *MemStore) all(ctx context.Context) ([]Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Record, 0, len(m.recs))
	for _, r := range m.recs {
		out = append(out, r)
	}
	return out, nil
}

func (m *MemStore) commit(ctx context.Context, ev evidence.NewEvent, rec Record) error {
	return m.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		m.mu.Lock()
		m.recs[key(rec.Kind, rec.ID)] = rec
		m.mu.Unlock()
		return nil
	})
}

func (m *MemStore) Save(ctx context.Context, kind, id string, content any, ifMatch int64) (Record, error) {
	return store{b: m}.Save(ctx, kind, id, content, ifMatch)
}

func (m *MemStore) Delete(ctx context.Context, kind, id string, ifMatch int64) error {
	return store{b: m}.Delete(ctx, kind, id, ifMatch)
}

func (m *MemStore) Get(ctx context.Context, kind, id string) (Record, bool, error) {
	return store{b: m}.Get(ctx, kind, id)
}
