package catalog_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/wernisag/ansible-cps/internal/catalog"
	"github.com/wernisag/ansible-cps/internal/evidence"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore/pgtest"
)

type catStore interface {
	Save(ctx context.Context, kind, id string, content any, ifMatch int64) (catalog.Record, error)
	Delete(ctx context.Context, kind, id string, ifMatch int64) error
	Get(ctx context.Context, kind, id string) (catalog.Record, bool, error)
	Evidence() evidence.Store
}

func runStoreTests(t *testing.T, s catStore) {
	ctx := context.Background()

	// нарушение схемы отклоняется с именем поля
	// AC: AC-FR02-1, AC-FS-3
	_, err := s.Save(ctx, "category", "c1", map[string]any{"id": "c1"}, 0)
	var inv catalog.InvalidInputError
	if !errors.As(err, &inv) {
		t.Fatalf("schema violation must be invalid_input: %v", err)
	}

	// валидное создание
	rec, err := s.Save(ctx, "category", "c1", catalog.Category{ID: "c1", Name: "Tools"}, 0)
	if err != nil || rec.Version != 1 {
		t.Fatalf("create: %+v %v", rec, err)
	}

	// дубликат id при создании
	// AC: AC-FR02-3
	_, err = s.Save(ctx, "category", "c1", catalog.Category{ID: "c1", Name: "X"}, 0)
	if !errors.Is(err, catalog.ErrDuplicateID) {
		t.Fatalf("duplicate id: %v", err)
	}

	// version_conflict
	// AC: AC-FR19-6, AC-FS-4
	_, err = s.Save(ctx, "category", "c1", catalog.Category{ID: "c1", Name: "Y"}, 99)
	if !errors.Is(err, catalog.ErrVersionConflict) {
		t.Fatalf("version conflict: %v", err)
	}
	rec2, err := s.Save(ctx, "category", "c1", catalog.Category{ID: "c1", Name: "Y"}, 1)
	if err != nil || rec2.Version != 2 || rec2.Hash == rec.Hash {
		t.Fatalf("update: %+v %v", rec2, err)
	}

	// catalog.changed с полным содержимым, версией, хэшами
	// AC: AC-FR19-5
	evs, err := s.Evidence().Read(ctx, "catalog:category/c1")
	if err != nil {
		t.Fatal(err)
	}
	var d evidence.CatalogChangedData
	if err := json.Unmarshal(evs[len(evs)-1].Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Version != 2 || d.HashBefore != rec.Hash || d.HashAfter != rec2.Hash || len(d.Content) == 0 {
		t.Fatalf("catalog.changed payload: %+v", d)
	}

	// Replay == проекция
	// AC: AC-FR19-7
	replayed, err := catalog.ReplayRecord(ctx, s.Evidence(), "category", "c1")
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := s.Get(ctx, "category", "c1")
	if err != nil {
		t.Fatal(err)
	}
	rc, err := evidence.Canonical(replayed)
	if err != nil {
		t.Fatal(err)
	}
	gc, err := evidence.Canonical(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(rc) != string(gc) {
		t.Fatalf("Replay != projection:\n%s\n%s", rc, gc)
	}

	// удаление при ссылках отказывает
	// AC: AC-FR19-8, AC-FS-40
	if _, err := s.Save(ctx, "grant", "g1", catalog.Grant{ID: "g1", Principal: catalog.Principal{Type: "group", Domain: "corp.example.com", SAM: "sw"}, Categories: []string{"c1"}}, 0); err != nil {
		t.Fatal(err)
	}
	err = s.Delete(ctx, "category", "c1", 2)
	var ref catalog.RefInUseError
	if !errors.As(err, &ref) || len(ref.Refs) == 0 {
		t.Fatalf("delete referenced must be catalog_ref_in_use: %v", err)
	}

	// удаление без ссылок — tombstone
	if _, err := s.Save(ctx, "category", "c2", catalog.Category{ID: "c2", Name: "Empty"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "category", "c2", 1); err != nil {
		t.Fatalf("delete unreferenced: %v", err)
	}
	rep2, err := catalog.ReplayRecord(ctx, s.Evidence(), "category", "c2")
	if err != nil || !rep2.Deleted {
		t.Fatalf("tombstone replay: %+v %v", rep2, err)
	}
}

func TestCatalogStoreMem(t *testing.T) {
	runStoreTests(t, catalog.NewMemStore())
}

func TestCatalogStorePG(t *testing.T) {
	pool := pgtest.Setup(t)
	runStoreTests(t, catalog.NewPGStore(pgstore.New(pool)))
}
