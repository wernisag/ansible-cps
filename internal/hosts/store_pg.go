package hosts

import (
	"context"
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

func (p *PGStore) readBlock(ctx context.Context, fqdn string) (BlockState, error) {
	b := BlockState{FQDN: fqdn}
	err := p.pool.QueryRow(ctx, `SELECT blocked, reason FROM host_blocks WHERE fqdn=$1`, fqdn).Scan(&b.Blocked, &b.Reason)
	if err == pgx.ErrNoRows {
		return b, nil
	}
	return b, err
}

func (p *PGStore) readKey(ctx context.Context, fqdn string) (KeyState, error) {
	k := KeyState{FQDN: fqdn}
	err := p.pool.QueryRow(ctx, `SELECT trusted, fingerprint, by FROM host_keys WHERE fqdn=$1`, fqdn).Scan(&k.Trusted, &k.Fingerprint, &k.By)
	if err == pgx.ErrNoRows {
		return k, nil
	}
	return k, err
}

type pgTxAccessor interface{ PG() pgx.Tx }

func (p *PGStore) commit(ctx context.Context, ev evidence.NewEvent, b BlockState, k KeyState) error {
	return p.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		acc, ok := tx.(pgTxAccessor)
		if !ok {
			return fmt.Errorf("hosts: PGStore requires a pgstore transaction")
		}
		q := acc.PG()
		if _, err := q.Exec(ctx, `INSERT INTO host_blocks (fqdn, blocked, reason) VALUES ($1,$2,$3)
			ON CONFLICT (fqdn) DO UPDATE SET blocked=$2, reason=$3`, b.FQDN, b.Blocked, b.Reason); err != nil {
			return err
		}
		_, err := q.Exec(ctx, `INSERT INTO host_keys (fqdn, trusted, fingerprint, by) VALUES ($1,$2,$3,$4)
			ON CONFLICT (fqdn) DO UPDATE SET trusted=$2, fingerprint=$3, by=$4`, k.FQDN, k.Trusted, k.Fingerprint, k.By)
		return err
	})
}

func (p *PGStore) Block(ctx context.Context, fqdn, reason, sourceEvent string) error {
	return store{b: p}.Block(ctx, fqdn, reason, sourceEvent)
}

func (p *PGStore) Unblock(ctx context.Context, fqdn, by, comment string) error {
	return store{b: p}.Unblock(ctx, fqdn, by, comment)
}

func (p *PGStore) TrustKey(ctx context.Context, fqdn, fingerprint, by string) error {
	return store{b: p}.TrustKey(ctx, fqdn, fingerprint, by)
}

func (p *PGStore) ReadBlock(ctx context.Context, fqdn string) (BlockState, error) {
	return store{b: p}.ReadBlock(ctx, fqdn)
}

func (p *PGStore) ReadKey(ctx context.Context, fqdn string) (KeyState, error) {
	return store{b: p}.ReadKey(ctx, fqdn)
}

func (p *PGStore) ReplayBlock(ctx context.Context, fqdn string) (BlockState, error) {
	return ReplayBlock(ctx, p.ev, fqdn)
}

func (p *PGStore) ReplayKey(ctx context.Context, fqdn string) (KeyState, error) {
	return ReplayKey(ctx, p.ev, fqdn)
}
