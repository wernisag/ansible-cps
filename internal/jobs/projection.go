package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

// Projection — инкрементальная проекция job в таблицы (ADR-0004: тот же tx,
// что и запись события). Истина — evidence; проекция восстановима Replay.
type Projection interface {
	Apply(ctx context.Context, tx evidence.Tx, jobID string, ev evidence.Event) error
	Read(ctx context.Context, jobID string) (JobState, error)
}

// Record атомарно append'ит событие и обновляет проекцию в одной транзакции.
func Record(ctx context.Context, store evidence.Store, proj Projection, jobID string, ev evidence.NewEvent) error {
	return store.Within(ctx, func(tx evidence.Tx) error {
		e, err := tx.Append(ctx, ev)
		if err != nil {
			return err
		}
		return proj.Apply(ctx, tx, jobID, e)
	})
}

// PGProjection — проекция в PostgreSQL (jobs/host_results).
type PGProjection struct {
	Pool *pgxpool.Pool
}

type pgTxAccessor interface{ PG() pgx.Tx }

func (p PGProjection) Apply(ctx context.Context, tx evidence.Tx, jobID string, ev evidence.Event) error {
	acc, ok := tx.(pgTxAccessor)
	if !ok {
		return fmt.Errorf("jobs: PGProjection requires a pgstore transaction")
	}
	q := acc.PG()
	switch ev.Type {
	case evidence.JobStateChanged:
		var d evidence.JobStateData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return err
		}
		_, err := q.Exec(ctx, `INSERT INTO jobs (id, status, reason) VALUES ($1,$2,$3)
			ON CONFLICT (id) DO UPDATE SET status=$2, reason=$3`, jobID, d.To, d.Reason)
		return err
	case evidence.HostStateChanged:
		var d evidence.HostStateData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return err
		}
		_, err := q.Exec(ctx, `INSERT INTO host_results (job_id, fqdn, status, reason) VALUES ($1,$2,$3,$4)
			ON CONFLICT (job_id, fqdn) DO UPDATE SET status=$3, reason=$4`, jobID, d.FQDN, d.To, d.Reason)
		return err
	case evidence.VerifyResult:
		var d evidence.VerifyResultData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return err
		}
		tag, err := q.Exec(ctx, `UPDATE host_results SET verification=$3 WHERE job_id=$1 AND fqdn=$2`, jobID, d.FQDN, d.Result)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("jobs: verify.result for unknown host %s", d.FQDN)
		}
		return nil
	default:
		return nil
	}
}

func (p PGProjection) Read(ctx context.Context, jobID string) (JobState, error) {
	var s JobState
	var status, reason string
	err := p.Pool.QueryRow(ctx, `SELECT status, reason FROM jobs WHERE id=$1`, jobID).Scan(&status, &reason)
	if err == pgx.ErrNoRows {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	st, err := ParseJobStatus(status)
	if err != nil {
		return s, err
	}
	s.Status, s.Reason = st, Reason(reason)
	rows, err := p.Pool.Query(ctx, `SELECT fqdn, status, reason, verification FROM host_results WHERE job_id=$1 ORDER BY fqdn`, jobID)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var fqdn, hs, hr, hv string
		if err := rows.Scan(&fqdn, &hs, &hr, &hv); err != nil {
			return s, err
		}
		hst, err := ParseHostStatus(hs)
		if err != nil {
			return s, err
		}
		h := HostResult{FQDN: fqdn, Status: hst, Reason: Reason(hr)}
		if hv != "" {
			v, err := ParseVerification(hv)
			if err != nil {
				return s, err
			}
			h.Verification = v
		}
		s.Hosts = append(s.Hosts, h)
	}
	return s, rows.Err()
}

// MemProjection — in-memory проекция для unit/property-тестов без PG.
type MemProjection struct {
	mu   sync.Mutex
	jobs map[string]JobState
}

func NewMemProjection() *MemProjection {
	return &MemProjection{jobs: map[string]JobState{}}
}

func (m *MemProjection) Apply(ctx context.Context, tx evidence.Tx, jobID string, ev evidence.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, err := ApplyEvent(m.jobs[jobID], ev)
	if err != nil {
		return err
	}
	m.jobs[jobID] = s
	return nil
}

func (m *MemProjection) Read(ctx context.Context, jobID string) (JobState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.jobs[jobID], nil
}
