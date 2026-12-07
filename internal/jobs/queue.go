package jobs

import (
	"context"
	"sync"
	"time"
)

// Queue — очередь job (ADR-0004: таблица в БД, FOR UPDATE SKIP LOCKED).
// Доступ только через этот интерфейс; замена на брокер не затрагивает модули.
type Queue interface {
	Enqueue(ctx context.Context, jobID string, now time.Time) error
	Claim(ctx context.Context, workerID string, now time.Time) (string, bool, error)
	Heartbeat(ctx context.Context, jobID, workerID string, now time.Time) error
	Complete(ctx context.Context, jobID string) error
	Expired(ctx context.Context, cutoff time.Time) ([]string, error)
}

type memQueueEntry struct {
	state     string
	workerID  string
	enqueued  time.Time
	heartbeat time.Time
}

type MemQueue struct {
	mu      sync.Mutex
	entries map[string]memQueueEntry
	order   []string
}

func NewMemQueue() *MemQueue {
	return &MemQueue{entries: map[string]memQueueEntry{}}
}

func (q *MemQueue) Enqueue(ctx context.Context, jobID string, now time.Time) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.entries[jobID] = memQueueEntry{state: "queued", enqueued: now}
	q.order = append(q.order, jobID)
	return nil
}

func (q *MemQueue) Claim(ctx context.Context, workerID string, now time.Time) (string, bool, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, id := range q.order {
		e := q.entries[id]
		if e.state == "queued" {
			e.state, e.workerID, e.heartbeat = "claimed", workerID, now
			q.entries[id] = e
			return id, true, nil
		}
	}
	return "", false, nil
}

func (q *MemQueue) Heartbeat(ctx context.Context, jobID, workerID string, now time.Time) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	e := q.entries[jobID]
	e.heartbeat = now
	q.entries[jobID] = e
	return nil
}

func (q *MemQueue) Complete(ctx context.Context, jobID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.entries, jobID)
	return nil
}

func (q *MemQueue) Expired(ctx context.Context, cutoff time.Time) ([]string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []string
	for id, e := range q.entries {
		if e.state == "claimed" && e.heartbeat.Before(cutoff) {
			out = append(out, id)
		}
	}
	return out, nil
}
