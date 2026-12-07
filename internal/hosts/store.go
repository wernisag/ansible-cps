package hosts

import (
	"context"
	"fmt"
	"sync"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

type backend interface {
	readBlock(ctx context.Context, fqdn string) (BlockState, error)
	readKey(ctx context.Context, fqdn string) (KeyState, error)
	commit(ctx context.Context, ev evidence.NewEvent, b BlockState, k KeyState) error
}

type store struct{ b backend }

func (s store) Block(ctx context.Context, fqdn, reason, sourceEvent string) error {
	if !ValidBlockingReason(reason) {
		return fmt.Errorf("hosts: reason %q is not blocking (FR-12)", reason)
	}
	b, err := s.b.readBlock(ctx, fqdn)
	if err != nil {
		return err
	}
	b.Blocked, b.Reason = true, reason
	ev := evidence.NewEvent{Stream: "host:" + fqdn, Type: evidence.HostBlocked, Actor: evidence.Actor{Kind: "system"}, Data: evidence.HostBlockData{FQDN: fqdn, Reason: reason, SourceEvent: sourceEvent}}
	k, err := s.b.readKey(ctx, fqdn)
	if err != nil {
		return err
	}
	return s.b.commit(ctx, ev, b, k)
}

func (s store) Unblock(ctx context.Context, fqdn, by, comment string) error {
	b, err := s.b.readBlock(ctx, fqdn)
	if err != nil {
		return err
	}
	b.Blocked, b.Reason = false, ""
	ev := evidence.NewEvent{Stream: "host:" + fqdn, Type: evidence.HostUnblocked, Actor: evidence.Actor{Kind: "subject", SID: by}, Data: evidence.HostBlockData{FQDN: fqdn, Comment: comment}}
	k, err := s.b.readKey(ctx, fqdn)
	if err != nil {
		return err
	}
	return s.b.commit(ctx, ev, b, k)
}

func (s store) TrustKey(ctx context.Context, fqdn, fingerprint, by string) error {
	k, err := s.b.readKey(ctx, fqdn)
	if err != nil {
		return err
	}
	k.Trusted, k.Fingerprint, k.By = true, fingerprint, by
	ev := evidence.NewEvent{Stream: "host:" + fqdn, Type: evidence.HostKeyTrusted, Actor: evidence.Actor{Kind: "system"}, Data: evidence.HostKeyData{FQDN: fqdn, Fingerprint: fingerprint, By: by}}
	b, err := s.b.readBlock(ctx, fqdn)
	if err != nil {
		return err
	}
	return s.b.commit(ctx, ev, b, k)
}

func (s store) ReadBlock(ctx context.Context, fqdn string) (BlockState, error) {
	return s.b.readBlock(ctx, fqdn)
}

func (s store) ReadKey(ctx context.Context, fqdn string) (KeyState, error) {
	return s.b.readKey(ctx, fqdn)
}

type MemStore struct {
	ev     *evidence.MemStore
	mu     sync.Mutex
	blocks map[string]BlockState
	keys   map[string]KeyState
}

func NewMemStore() *MemStore {
	return &MemStore{ev: evidence.NewMemStore(), blocks: map[string]BlockState{}, keys: map[string]KeyState{}}
}

func (m *MemStore) Evidence() evidence.Store { return m.ev }

func (m *MemStore) readBlock(ctx context.Context, fqdn string) (BlockState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.blocks[fqdn]
	b.FQDN = fqdn
	return b, nil
}

func (m *MemStore) readKey(ctx context.Context, fqdn string) (KeyState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.keys[fqdn]
	k.FQDN = fqdn
	return k, nil
}

func (m *MemStore) commit(ctx context.Context, ev evidence.NewEvent, b BlockState, k KeyState) error {
	return m.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		m.mu.Lock()
		m.blocks[b.FQDN] = b
		m.keys[k.FQDN] = k
		m.mu.Unlock()
		return nil
	})
}

func (m *MemStore) Block(ctx context.Context, fqdn, reason, sourceEvent string) error {
	return store{b: m}.Block(ctx, fqdn, reason, sourceEvent)
}

func (m *MemStore) Unblock(ctx context.Context, fqdn, by, comment string) error {
	return store{b: m}.Unblock(ctx, fqdn, by, comment)
}

func (m *MemStore) TrustKey(ctx context.Context, fqdn, fingerprint, by string) error {
	return store{b: m}.TrustKey(ctx, fqdn, fingerprint, by)
}

func (m *MemStore) ReadBlock(ctx context.Context, fqdn string) (BlockState, error) {
	return store{b: m}.ReadBlock(ctx, fqdn)
}

func (m *MemStore) ReadKey(ctx context.Context, fqdn string) (KeyState, error) {
	return store{b: m}.ReadKey(ctx, fqdn)
}

func (m *MemStore) ReplayBlock(ctx context.Context, fqdn string) (BlockState, error) {
	return ReplayBlock(ctx, m.ev, fqdn)
}

func (m *MemStore) ReplayKey(ctx context.Context, fqdn string) (KeyState, error) {
	return ReplayKey(ctx, m.ev, fqdn)
}
