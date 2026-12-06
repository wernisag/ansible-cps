package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	yaml "go.yaml.in/yaml/v3"
)

func Compile(schemaJSON []byte) (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", doc); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return c.Compile("schema.json")
}

// ValidateData проверяет YAML-запись по скомпилированной схеме; ошибка содержит путь поля.
func ValidateData(sch *jsonschema.Schema, yamlData []byte) error {
	var v any
	if err := yaml.Unmarshal(yamlData, &v); err != nil {
		return fmt.Errorf("yaml: %w", err)
	}
	j, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("yaml→json: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(j))
	if err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	if err := sch.Validate(instance); err != nil {
		var ve *jsonschema.ValidationError
		if errors.As(err, &ve) {
			var parts []string
			collectOutput(ve.BasicOutput(), &parts)
			return fmt.Errorf("%s", strings.Join(parts, "; "))
		}
		return err
	}
	return nil
}

func collectOutput(u *jsonschema.OutputUnit, parts *[]string) {
	if u.Error != nil {
		loc := u.InstanceLocation
		if loc == "" {
			loc = "/"
		}
		*parts = append(*parts, fmt.Sprintf("%s: %s", loc, u.Error.String()))
	}
	for _, sub := range u.Errors {
		collectOutput(&sub, parts)
	}
}

var compiled = struct {
	sync.Mutex
	m map[string]*jsonschema.Schema
}{m: map[string]*jsonschema.Schema{}}

// Validate проверяет запись по схеме, порождённой из Go-типа.
func Validate(kind string, yamlData []byte) error {
	compiled.Lock()
	defer compiled.Unlock()
	sch, ok := compiled.m[kind]
	if !ok {
		schemaJSON, err := SchemaJSON(kind)
		if err != nil {
			return err
		}
		sch, err = Compile(schemaJSON)
		if err != nil {
			return err
		}
		compiled.m[kind] = sch
	}
	return ValidateData(sch, yamlData)
}
