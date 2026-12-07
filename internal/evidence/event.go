// Package evidence — append-only журнал свидетельств (docs/05, принцип 6).
// Без внутренних зависимостей (docs/02): доменные типы событий используют
// примитивы; fold-функции Replay живут в модулях-владельцах.
package evidence

import (
	"context"
	"encoding/json"
	"time"
)

type Actor struct {
	Kind string `json:"kind"` // subject | system
	SID  string `json:"sid,omitempty"`
}

type NotChecked struct {
	What string `json:"what"`
	Why  string `json:"why"`
}

type Event struct {
	EventID    string          `json:"event_id"`
	Stream     string          `json:"stream"`
	Seq        int64           `json:"seq"`
	At         time.Time       `json:"at"`
	Type       EventType       `json:"type"`
	Actor      Actor           `json:"actor"`
	Data       json.RawMessage `json:"data"`
	Basis      []string        `json:"basis,omitempty"`
	Checked    []string        `json:"checked"`
	NotChecked []NotChecked    `json:"not_checked"`
	PrevHash   string          `json:"prev_hash"`
	Hash       string          `json:"hash"`
}

// NewEvent — типизированный вход Append: секретов физически нет.
type NewEvent struct {
	Stream     string
	Type       EventType
	Actor      Actor
	Data       any
	Basis      []string
	Checked    []string
	NotChecked []NotChecked
	At         time.Time
}

type Store interface {
	Append(ctx context.Context, e NewEvent) (Event, error)
	Read(ctx context.Context, stream string) ([]Event, error)
	Within(ctx context.Context, fn func(Tx) error) error
}

type Tx interface {
	Append(ctx context.Context, e NewEvent) (Event, error)
	Read(ctx context.Context, stream string) ([]Event, error)
}
