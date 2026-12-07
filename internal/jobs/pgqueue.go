package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGQueue struct {
	Pool *pgxpool.Pool
}

func (q PGQueue) Enqueue(ctx context.Context, jobID string, now time.Time) error {
	_, err := q.Pool.Exec(ctx, `INSERT INTO job_queue (job_id, state, enqueued_at) VALUES ($1,'queued',$2)
		ON CONFLICT (job_id) DO NOTHING`, jobID, now)
	return err
}

func (q PGQueue) Claim(ctx context.Context, workerID string, now time.Time) (string, bool, error) {
	var id string
	err := q.Pool.QueryRow(ctx, `UPDATE job_queue SET state='claimed', worker_id=$1, heartbeat_at=$2
		WHERE job_id = (SELECT job_id FROM job_queue WHERE state='queued' ORDER BY enqueued_at FOR UPDATE SKIP LOCKED LIMIT 1)
		RETURNING job_id`, workerID, now).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

func (q PGQueue) Heartbeat(ctx context.Context, jobID, workerID string, now time.Time) error {
	_, err := q.Pool.Exec(ctx, `UPDATE job_queue SET heartbeat_at=$3 WHERE job_id=$1 AND worker_id=$2`, jobID, workerID, now)
	return err
}

func (q PGQueue) Complete(ctx context.Context, jobID string) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM job_queue WHERE job_id=$1`, jobID)
	return err
}

func (q PGQueue) Expired(ctx context.Context, cutoff time.Time) ([]string, error) {
	rows, err := q.Pool.Query(ctx, `SELECT job_id FROM job_queue WHERE state='claimed' AND heartbeat_at < $1`, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
