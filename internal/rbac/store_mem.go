package rbac

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

type MemStore struct {
	ev       *evidence.MemStore
	mu       sync.Mutex
	bindings map[string]Binding
	system   map[string]json.RawMessage
}

func NewMemStore() *MemStore {
	return &MemStore{ev: evidence.NewMemStore(), bindings: map[string]Binding{}, system: map[string]json.RawMessage{}}
}

func (m *MemStore) Evidence() evidence.Store { return m.ev }

func (m *MemStore) readBinding(ctx context.Context, id string) (Binding, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bindings[id]
	return b, ok, nil
}

func (m *MemStore) commitBinding(ctx context.Context, ev evidence.NewEvent, b Binding) error {
	return m.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		m.mu.Lock()
		m.bindings[b.ID] = b
		m.mu.Unlock()
		return nil
	})
}

func (m *MemStore) readSystem(ctx context.Context, key string) (json.RawMessage, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.system[key]
	return v, ok, nil
}

func (m *MemStore) commitSystem(ctx context.Context, ev evidence.NewEvent, key string, value json.RawMessage) error {
	return m.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		m.mu.Lock()
		m.system[key] = value
		m.mu.Unlock()
		return nil
	})
}

func (m *MemStore) core(protected PrincipalRef) store { return store{b: m, protected: protected} }

func (m *MemStore) SaveBinding(ctx context.Context, b Binding, ifMatch int64, protected PrincipalRef) (Binding, error) {
	return m.core(protected).SaveBinding(ctx, b, ifMatch)
}

func (m *MemStore) DeleteBinding(ctx context.Context, id string, ifMatch int64, protected PrincipalRef) error {
	return m.core(protected).DeleteBinding(ctx, id, ifMatch)
}

func (m *MemStore) GetBinding(ctx context.Context, id string) (Binding, bool, error) {
	return m.core(PrincipalRef{}).GetBinding(ctx, id)
}

func (m *MemStore) EnsureBootstrap(ctx context.Context, admin PrincipalRef) error {
	return EnsureBootstrap(ctx, m.core(admin), admin)
}

func (m *MemStore) ReplayBinding(ctx context.Context, id string) (Binding, error) {
	return ReplayBinding(ctx, m.ev, id)
}
