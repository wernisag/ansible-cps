package catalog

import (
	"context"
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

func (p *PGStore) read(ctx context.Context, kind, id string) (Record, bool, error) {
	var r Record
	err := p.pool.QueryRow(ctx, `SELECT kind, id, version, content, content_hash, deleted FROM catalog_records WHERE kind=$1 AND id=$2`, kind, id).
		Scan(&r.Kind, &r.ID, &r.Version, &r.Content, &r.Hash, &r.Deleted)
	if errors.Is(err, pgx.ErrNoRows) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	return r, true, nil
}

func (p *PGStore) all(ctx context.Context) ([]Record, error) {
	rows, err := p.pool.Query(ctx, `SELECT kind, id, version, content, content_hash, deleted FROM catalog_records`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var r Record
		if err := rows.Scan(&r.Kind, &r.ID, &r.Version, &r.Content, &r.Hash, &r.Deleted); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type pgTxAccessor interface{ PG() pgx.Tx }

func (p *PGStore) commit(ctx context.Context, ev evidence.NewEvent, rec Record) error {
	return p.ev.Within(ctx, func(tx evidence.Tx) error {
		if _, err := tx.Append(ctx, ev); err != nil {
			return err
		}
		acc, ok := tx.(pgTxAccessor)
		if !ok {
			return fmt.Errorf("catalog: PGStore requires a pgstore transaction")
		}
		_, err := acc.PG().Exec(ctx, `INSERT INTO catalog_records (kind, id, version, content, content_hash, deleted)
			VALUES ($1,$2,$3,$4::jsonb,$5,$6)
			ON CONFLICT (kind, id) DO UPDATE SET version=$3, content=$4::jsonb, content_hash=$5, deleted=$6`,
			rec.Kind, rec.ID, rec.Version, string(rec.Content), rec.Hash, rec.Deleted)
		return err
	})
}

func (p *PGStore) Save(ctx context.Context, kind, id string, content any, ifMatch int64) (Record, error) {
	return store{b: p}.Save(ctx, kind, id, content, ifMatch)
}

func (p *PGStore) Delete(ctx context.Context, kind, id string, ifMatch int64) error {
	return store{b: p}.Delete(ctx, kind, id, ifMatch)
}

func (p *PGStore) Get(ctx context.Context, kind, id string) (Record, bool, error) {
	return store{b: p}.Get(ctx, kind, id)
}
