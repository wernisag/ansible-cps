package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

var (
	ErrVersionConflict = errors.New("catalog: version_conflict")
	ErrDuplicateID     = errors.New("catalog: duplicate id")
	ErrNotFound        = errors.New("catalog: record not found")
)

type InvalidInputError struct{ Field, Msg string }

func (e InvalidInputError) Error() string { return "catalog: invalid_input: " + e.Field + ": " + e.Msg }

type RefInUseError struct{ Refs []string }

func (e RefInUseError) Error() string { return fmt.Sprintf("catalog: catalog_ref_in_use: %v", e.Refs) }

// Record — проекция записи каталога (поток catalog:<kind>/<id>).
type Record struct {
	Kind    string
	ID      string
	Version int64
	Content json.RawMessage
	Hash    string
	Deleted bool
}

func contentHash(content any) (string, json.RawMessage, error) {
	raw, err := json.Marshal(content)
	if err != nil {
		return "", nil, err
	}
	can, err := evidence.Canonical(content)
	if err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(can)
	return hex.EncodeToString(sum[:]), raw, nil
}

// backend — абстракция хранения: чтение записей и атомарный commit
// (событие catalog.changed + проекция в одной транзакции, ADR-0003).
type backend interface {
	read(ctx context.Context, kind, id string) (Record, bool, error)
	all(ctx context.Context) ([]Record, error)
	commit(ctx context.Context, ev evidence.NewEvent, rec Record) error
}

type store struct{ b backend }

func (s store) Save(ctx context.Context, kind, id string, content any, ifMatch int64) (Record, error) {
	if err := Validate(kind, mustJSON(content)); err != nil {
		return Record{}, InvalidInputError{Field: kind, Msg: err.Error()}
	}
	cur, exists, err := s.b.read(ctx, kind, id)
	if err != nil {
		return Record{}, err
	}
	if exists && cur.Deleted {
		exists = false
	}
	if !exists {
		if ifMatch != 0 {
			return Record{}, ErrVersionConflict
		}
	} else {
		if ifMatch == 0 {
			return Record{}, ErrDuplicateID
		}
		if ifMatch != cur.Version {
			return Record{}, ErrVersionConflict
		}
	}
	hash, raw, err := contentHash(content)
	if err != nil {
		return Record{}, err
	}
	rec := Record{Kind: kind, ID: id, Version: cur.Version + 1, Content: raw, Hash: hash}
	if err := s.checkRefs(ctx, rec, false); err != nil {
		return Record{}, err
	}
	before := ""
	if exists {
		before = cur.Hash
	}
	ev := evidence.NewEvent{
		Stream: "catalog:" + kind + "/" + id, Type: evidence.CatalogChanged, Actor: evidence.Actor{Kind: "system"},
		Data: evidence.CatalogChangedData{Kind: kind, ID: id, Content: raw, Version: rec.Version, HashBefore: before, HashAfter: hash, Deleted: false},
	}
	if err := s.b.commit(ctx, ev, rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (s store) Delete(ctx context.Context, kind, id string, ifMatch int64) error {
	cur, exists, err := s.b.read(ctx, kind, id)
	if err != nil {
		return err
	}
	if !exists || cur.Deleted {
		return ErrNotFound
	}
	if ifMatch != cur.Version {
		return ErrVersionConflict
	}
	if err := s.checkRefs(ctx, cur, true); err != nil {
		return err
	}
	rec := Record{Kind: kind, ID: id, Version: cur.Version + 1, Content: cur.Content, Hash: cur.Hash, Deleted: true}
	ev := evidence.NewEvent{
		Stream: "catalog:" + kind + "/" + id, Type: evidence.CatalogChanged, Actor: evidence.Actor{Kind: "system"},
		Data: evidence.CatalogChangedData{Kind: kind, ID: id, Content: cur.Content, Version: rec.Version, HashBefore: cur.Hash, HashAfter: cur.Hash, Deleted: true},
	}
	return s.b.commit(ctx, ev, rec)
}

// checkRefs: при сохранении — ссылки новой записи существуют; при удалении —
// на запись никто не ссылается (catalog_ref_in_use, без каскада).
func (s store) checkRefs(ctx context.Context, rec Record, deleting bool) error {
	recs, err := s.b.all(ctx)
	if err != nil {
		return err
	}
	set := Set{}
	for _, r := range recs {
		if r.Deleted || (r.Kind == rec.Kind && r.ID == rec.ID) {
			continue
		}
		addToSet(&set, r)
	}
	if !deleting {
		addToSet(&set, rec)
	}
	problems := ValidateSet(set)
	if deleting {
		var refs []string
		for _, p := range problems {
			refs = append(refs, p.String())
		}
		if len(refs) > 0 {
			return RefInUseError{Refs: refs}
		}
		return nil
	}
	for _, p := range problems {
		if p.ID == rec.ID {
			return InvalidInputError{Field: p.Field, Msg: p.String()}
		}
	}
	return nil
}

func addToSet(set *Set, r Record) {
	switch r.Kind {
	case "software":
		var sw Software
		if json.Unmarshal(r.Content, &sw) == nil {
			set.Software = append(set.Software, sw)
		}
	case "category":
		var c Category
		if json.Unmarshal(r.Content, &c) == nil {
			set.Categories = append(set.Categories, c)
		}
	case "grant":
		var g Grant
		if json.Unmarshal(r.Content, &g) == nil {
			set.Grants = append(set.Grants, g)
		}
	}
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func (s store) Get(ctx context.Context, kind, id string) (Record, bool, error) {
	return s.b.read(ctx, kind, id)
}

// ReplayRecord восстанавливает запись из потока catalog:<kind>/<id> (AC-FR19-7).
func ReplayRecord(ctx context.Context, ev evidence.Store, kind, id string) (Record, error) {
	return evidence.Replay(ctx, ev, "catalog:"+kind+"/"+id, func(evs []evidence.Event) (Record, error) {
		var rec Record
		for _, e := range evs {
			if e.Type != evidence.CatalogChanged {
				continue
			}
			var d evidence.CatalogChangedData
			if err := json.Unmarshal(e.Data, &d); err != nil {
				return Record{}, err
			}
			rec = Record{Kind: d.Kind, ID: d.ID, Version: d.Version, Content: d.Content, Hash: d.HashAfter, Deleted: d.Deleted}
		}
		return rec, nil
	})
}
