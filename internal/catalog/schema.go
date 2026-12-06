package catalog

import (
	"encoding/json"
	"fmt"

	"github.com/invopop/jsonschema"
	orderedmap "github.com/wk8/go-ordered-map/v2"
)

var kinds = map[string]func() any{
	"software": func() any { return &Software{} },
	"category": func() any { return &Category{} },
	"grant":    func() any { return &Grant{} },
}

func Kinds() []string { return []string{"software", "category", "grant"} }

// Schema — генерация JSON Schema из Go-типа (владелец схемы, ADR-0003 п.4).
func Schema(kind string) (*jsonschema.Schema, error) {
	ctor, ok := kinds[kind]
	if !ok {
		return nil, fmt.Errorf("unknown catalog kind %q", kind)
	}
	r := &jsonschema.Reflector{DoNotReference: true}
	s := r.Reflect(ctor())
	if kind == "software" {
		platforms, ok := s.Properties.Get("platforms")
		if !ok {
			return nil, fmt.Errorf("software schema: platforms property missing")
		}
		win, ok := platforms.Properties.Get("windows")
		if !ok {
			return nil, fmt.Errorf("software schema: windows property missing")
		}
		win.AllOf = []*jsonschema.Schema{
			{
				If:   &jsonschema.Schema{Properties: prop("manager", &jsonschema.Schema{Enum: []any{"choco", "winget"}})},
				Then: &jsonschema.Schema{Required: []string{"package"}},
			},
			{
				If:   &jsonschema.Schema{Properties: prop("manager", &jsonschema.Schema{Const: "file"})},
				Then: &jsonschema.Schema{Required: []string{"artifact", "installer"}},
			},
		}
	}
	return s, nil
}

func SchemaJSON(kind string) ([]byte, error) {
	s, err := Schema(kind)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(s, "", "  ")
}

func prop(name string, s *jsonschema.Schema) *orderedmap.OrderedMap[string, *jsonschema.Schema] {
	m := jsonschema.NewProperties()
	m.Set(name, s)
	return m
}
