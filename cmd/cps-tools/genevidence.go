package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

const (
	eventTypesBegin = "<!-- BEGIN GENERATED: event-types -->"
	eventTypesEnd   = "<!-- END GENERATED -->"
)

func renderEventTypes() string {
	var b strings.Builder
	b.WriteString("| Тип | Когда | Ключевые данные |\n")
	b.WriteString("|---|---|---|\n")
	for _, d := range evidence.EventCatalog() {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", d.Type, d.When, d.KeyData)
	}
	return b.String()
}

// genEventTypes: таблица docs/05 §3 и OpenAPI-enum генерируются из Go-каталога
// типов событий (владелец — internal/evidence).
func genEventTypes(root string) error {
	path := filepath.Join(root, "docs", "05-evidence.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	doc := string(data)
	start := strings.Index(doc, eventTypesBegin)
	if start < 0 {
		return fmt.Errorf("docs/05: marker %q not found", eventTypesBegin)
	}
	rest := doc[start+len(eventTypesBegin):]
	stop := strings.Index(rest, eventTypesEnd)
	if stop < 0 {
		return fmt.Errorf("docs/05: end marker after event-types not found")
	}
	doc = doc[:start+len(eventTypesBegin)] + "\n" + renderEventTypes() + rest[stop:]
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		return err
	}
	var y strings.Builder
	fmt.Fprintf(&y, "# %s\n", genHeader)
	y.WriteString("components:\n  schemas:\n    EventType:\n      type: string\n      enum:\n")
	for _, d := range evidence.EventCatalog() {
		fmt.Fprintf(&y, "        - %s\n", d.Type)
	}
	return os.WriteFile(filepath.Join(root, "api", "event-types.gen.yaml"), []byte(y.String()), 0o644)
}
