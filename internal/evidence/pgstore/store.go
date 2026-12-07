package pgstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

type Store struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, now: time.Now}
}

// Pool даёт доступ к пулу для доменных проекций (чтение).
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

func (s *Store) Append(ctx context.Context, e evidence.NewEvent) (evidence.Event, error) {
	var out evidence.Event
	err := s.Within(ctx, func(tx evidence.Tx) error {
		ev, err := tx.Append(ctx, e)
		if err != nil {
			return err
		}
		out = ev
		return nil
	})
	return out, err
}

func (s *Store) Read(ctx context.Context, stream string) ([]evidence.Event, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()
	evs, err := readEvents(ctx, conn, stream)
	if err != nil {
		return nil, err
	}
	if err := evidence.VerifyChain(evs); err != nil {
		return nil, err
	}
	return evs, nil
}

func (s *Store) Within(ctx context.Context, fn func(evidence.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(pgTx{tx: tx, now: s.now}); err != nil {
		tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

type pgTx struct {
	tx  pgx.Tx
	now func() time.Time
}

// PG даёт доменным проекциям тот же транзакционный контекст (ADR-0004).
func (t pgTx) PG() pgx.Tx { return t.tx }

func (t pgTx) Append(ctx context.Context, e evidence.NewEvent) (evidence.Event, error) {
	last, err := readEvents(ctx, t.tx, e.Stream)
	if err != nil {
		return evidence.Event{}, err
	}
	ev, err := evidence.BuildEvent(last, e, t.now(), "")
	if err != nil {
		return evidence.Event{}, err
	}
	if err := insertEvent(ctx, t.tx, ev); err != nil {
		return evidence.Event{}, err
	}
	return ev, nil
}

func (t pgTx) Read(ctx context.Context, stream string) ([]evidence.Event, error) {
	evs, err := readEvents(ctx, t.tx, stream)
	if err != nil {
		return nil, err
	}
	if err := evidence.VerifyChain(evs); err != nil {
		return nil, err
	}
	return evs, nil
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func readEvents(ctx context.Context, q querier, stream string) ([]evidence.Event, error) {
	rows, err := q.Query(ctx, `SELECT event_id, stream, seq, at, type, actor, data, basis, checked, not_checked, prev_hash, hash FROM evidence WHERE stream=$1 ORDER BY seq`, stream)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []evidence.Event
	for rows.Next() {
		var ev evidence.Event
		var actor, data, basis, checked, notChecked []byte
		var typ string
		if err := rows.Scan(&ev.EventID, &ev.Stream, &ev.Seq, &ev.At, &typ, &actor, &data, &basis, &checked, &notChecked, &ev.PrevHash, &ev.Hash); err != nil {
			return nil, err
		}
		ev.Type = evidence.EventType(typ)
		ev.Data = data
		ev.At = ev.At.UTC()
		if err := unmarshalIf(actor, &ev.Actor); err != nil {
			return nil, err
		}
		if err := unmarshalIf(basis, &ev.Basis); err != nil {
			return nil, err
		}
		if err := unmarshalIf(checked, &ev.Checked); err != nil {
			return nil, err
		}
		if err := unmarshalIf(notChecked, &ev.NotChecked); err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

func unmarshalIf(b []byte, target any) error {
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, target)
}

func insertEvent(ctx context.Context, tx pgx.Tx, ev evidence.Event) error {
	actor, err := json.Marshal(ev.Actor)
	if err != nil {
		return err
	}
	basis, err := json.Marshal(ev.Basis)
	if err != nil {
		return err
	}
	checked, err := json.Marshal(ev.Checked)
	if err != nil {
		return err
	}
	notChecked, err := json.Marshal(ev.NotChecked)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO evidence (event_id, stream, seq, at, type, actor, data, basis, checked, not_checked, prev_hash, hash)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7::jsonb,$8::jsonb,$9::jsonb,$10::jsonb,$11,$12)`,
		ev.EventID, ev.Stream, ev.Seq, ev.At, string(ev.Type), string(actor), string(ev.Data), string(basis), string(checked), string(notChecked), ev.PrevHash, ev.Hash)
	if err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}
	return nil
}
