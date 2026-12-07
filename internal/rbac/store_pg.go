package rbac

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
)

type PGStore struct {
	ev   *pgstore.Store
	pool *pgxpool.Pool
}

func NewPGStore(ev *pgstore.Store) *PGStore {
	return &PGStore{ev: ev, pool: ev.Pool()}
}

func (p *PGStore) Evidence() evidence.Store { return p.ev }

func (p *PGStore) readBinding(ctx context.Context, id string) (Binding, bool, error) {
	var b Binding
	var subj, scope []byte
	err := p.pool.QueryRow(ctx, `SELECT id, role, subject, scope, version, deleted FROM rbac_bindings WHERE id=$1`, id).
		Scan(&b.ID, &b.Role, &subj, &scope, &b.Version, &b.Deleted)
	if errors.Is(err, pgx.ErrNoRows) {
		return Binding{}, false, nil
	}
	if err != nil {
		return Binding{}, false, err
	}
	if err := json.Unmarshal(subj, &b.Subject); err != nil {
		return Binding{}, false, err
	}
	if err := json.Unmarshal(scope, &b.Scope); err != nil {
		return Binding{}, false, err
	}
	return b, true, nil
}

type pgTxAccessor interface{ PG() pgx.Tx }

func (p *PGStore) commitBinding(ctx context.Context, ev evidence.NewEvent, b Binding) error {
	return p.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		acc, ok := tx.(pgTxAccessor)
		if !ok {
			return fmt.Errorf("rbac: PGStore requires a pgstore transaction")
		}
		subj, err := json.Marshal(b.Subject)
		if err != nil {
			return err
		}
		scope, err := json.Marshal(b.Scope)
		if err != nil {
			return err
		}
		_, err = acc.PG().Exec(ctx, `INSERT INTO rbac_bindings (id, role, subject, scope, version, deleted)
			VALUES ($1,$2,$3::jsonb,$4::jsonb,$5,$6)
			ON CONFLICT (id) DO UPDATE SET role=$2, subject=$3::jsonb, scope=$4::jsonb, version=$5, deleted=$6`,
			b.ID, b.Role, string(subj), string(scope), b.Version, b.Deleted)
		return err
	})
}

func (p *PGStore) readSystem(ctx context.Context, key string) (json.RawMessage, bool, error) {
	var v []byte
	err := p.pool.QueryRow(ctx, `SELECT value FROM system_state WHERE key=$1`, key).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return v, true, nil
}

func (p *PGStore) commitSystem(ctx context.Context, ev evidence.NewEvent, key string, value json.RawMessage) error {
	return p.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		acc, ok := tx.(pgTxAccessor)
		if !ok {
			return fmt.Errorf("rbac: PGStore requires a pgstore transaction")
		}
		_, err := acc.PG().Exec(ctx, `INSERT INTO system_state (key, value) VALUES ($1,$2::jsonb)
			ON CONFLICT (key) DO UPDATE SET value=$2::jsonb`, key, string(value))
		return err
	})
}

func (p *PGStore) core(protected PrincipalRef) store { return store{b: p, protected: protected} }

func (p *PGStore) SaveBinding(ctx context.Context, b Binding, ifMatch int64, protected PrincipalRef) (Binding, error) {
	return p.core(protected).SaveBinding(ctx, b, ifMatch)
}

func (p *PGStore) DeleteBinding(ctx context.Context, id string, ifMatch int64, protected PrincipalRef) error {
	return p.core(protected).DeleteBinding(ctx, id, ifMatch)
}

func (p *PGStore) GetBinding(ctx context.Context, id string) (Binding, bool, error) {
	return p.core(PrincipalRef{}).GetBinding(ctx, id)
}

func (p *PGStore) EnsureBootstrap(ctx context.Context, admin PrincipalRef) error {
	return EnsureBootstrap(ctx, p.core(admin), admin)
}

func (p *PGStore) ReplayBinding(ctx context.Context, id string) (Binding, error) {
	return ReplayBinding(ctx, p.ev, id)
}
