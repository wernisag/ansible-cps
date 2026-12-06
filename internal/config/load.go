package config

import (
	"bytes"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

type FieldError struct {
	Key string
	Msg string
}

func (e FieldError) Error() string { return e.Key + ": " + e.Msg }

// Load разбирает YAML конфигурации: применяет явные умолчания из типа,
// проверяет обязательные параметры и структуру (офлайн, AC-FR18-1/5).
func Load(data []byte) (*Config, []FieldError) {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, []FieldError{{Key: "(file)", Msg: fmt.Sprintf("yaml: %v", err)}}
	}
	if raw == nil {
		raw = map[string]any{}
	}
	params := Registry()
	applyDefaults(raw, params)
	var errs []FieldError
	errs = append(errs, checkRequired(raw, params)...)
	errs = append(errs, checkEnumsAndRefs(raw, params)...)
	merged, err := yaml.Marshal(raw)
	if err != nil {
		return nil, append(errs, FieldError{Key: "(file)", Msg: err.Error()})
	}
	dec := yaml.NewDecoder(bytes.NewReader(merged))
	dec.KnownFields(true)
	var cfg Config
	if err := dec.Decode(&cfg); err != nil {
		errs = append(errs, FieldError{Key: "(file)", Msg: fmt.Sprintf("unknown or mistyped fields: %v", err)})
	}
	errs = append(errs, cfg.Validate()...)
	if len(errs) > 0 {
		return &cfg, errs
	}
	return &cfg, nil
}

func applyDefaults(raw map[string]any, params []Param) {
	for _, p := range params {
		if !p.HasDefault {
			continue
		}
		val, err := defaultValue(p)
		if err != nil {
			panic(fmt.Sprintf("config registry: bad default for %s: %v", p.Key, err))
		}
		setDefault(raw, strings.Split(p.Key, "."), val)
	}
}

func defaultValue(p Param) (any, error) {
	t := p.typ
	if t.Kind() == reflect.Slice {
		if p.Default == "" {
			return []any{}, nil
		}
		var out []any
		for _, s := range strings.Split(p.Default, ",") {
			out = append(out, strings.TrimSpace(s))
		}
		return out, nil
	}
	switch t.Kind() {
	case reflect.String:
		return p.Default, nil
	case reflect.Int:
		return strconv.Atoi(p.Default)
	case reflect.Bool:
		return strconv.ParseBool(p.Default)
	default:
		return nil, fmt.Errorf("unsupported default kind %s", t.Kind())
	}
}

func setDefault(m map[string]any, segs []string, val any) {
	seg := segs[0]
	isList := strings.HasSuffix(seg, "[]")
	name := strings.TrimSuffix(seg, "[]")
	if len(segs) == 1 && !isList {
		if _, ok := m[name]; !ok {
			m[name] = val
		}
		return
	}
	child, ok := m[name]
	if isList {
		if !ok {
			return
		}
		list, ok := child.([]any)
		if !ok {
			return
		}
		for _, elem := range list {
			if em, ok := elem.(map[string]any); ok {
				setDefault(em, segs[1:], val)
			}
		}
		return
	}
	if !ok {
		child = map[string]any{}
		m[name] = child
	}
	if cm, ok := child.(map[string]any); ok {
		setDefault(cm, segs[1:], val)
	}
}

func checkRequired(raw map[string]any, params []Param) []FieldError {
	var errs []FieldError
	byKey := map[string]Param{}
	for _, p := range params {
		byKey[p.Key] = p
	}
	for _, p := range params {
		if p.HasDefault || p.Req != "" {
			continue
		}
		walkPresence(raw, strings.Split(p.Key, "."), "", byKey, &errs)
	}
	return errs
}

func walkPresence(node any, segs []string, prefix string, byKey map[string]Param, errs *[]FieldError) {
	seg := segs[0]
	isList := strings.HasSuffix(seg, "[]")
	name := strings.TrimSuffix(seg, "[]")
	key := name
	if prefix != "" {
		key = prefix + "." + name
	}
	missing := func() {
		*errs = append(*errs, FieldError{Key: key, Msg: "required parameter is not set"})
	}
	m, ok := node.(map[string]any)
	if !ok {
		missing()
		return
	}
	child, present := m[name]
	if isList && len(segs) > 1 {
		if p, isParam := byKey[key+"[]"]; isParam && p.HasDefault {
			if !present || child == nil {
				return
			}
			if list, isSlice := child.([]any); isSlice && len(list) == 0 {
				return
			}
		}
	}
	if !present || child == nil {
		missing()
		return
	}
	if isList {
		list, ok := child.([]any)
		if !ok || len(list) == 0 {
			*errs = append(*errs, FieldError{Key: key, Msg: "required list is empty"})
			return
		}
		for i, elem := range list {
			walkPresence(elem, segs[1:], fmt.Sprintf("%s[%d]", key, i), byKey, errs)
		}
		return
	}
	if len(segs) > 1 {
		walkPresence(child, segs[1:], key, byKey, errs)
		return
	}
	if !nonEmpty(child) {
		*errs = append(*errs, FieldError{Key: key, Msg: "required parameter is empty"})
	}
}

func nonEmpty(v any) bool {
	switch t := v.(type) {
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	case int:
		return t != 0
	case bool:
		return true
	default:
		return v != nil
	}
}

func checkEnumsAndRefs(raw map[string]any, params []Param) []FieldError {
	var errs []FieldError
	for _, p := range params {
		values := valuesAt(raw, strings.Split(p.Key, "."))
		for _, v := range values {
			s, ok := v.(string)
			if !ok {
				continue
			}
			if allowed, ok := enumValues(p.Format); ok && s != "" {
				if !contains(allowed, s) {
					errs = append(errs, FieldError{Key: p.Key, Msg: fmt.Sprintf("value %q not in %s", s, strings.Join(allowed, "|"))})
				}
			}
			if p.Format == "secret-ref" && s != "" && !strings.HasPrefix(s, "file:") && !strings.HasPrefix(s, "vault:") {
				errs = append(errs, FieldError{Key: p.Key, Msg: "secret reference must start with file: or vault:"})
			}
		}
	}
	return errs
}

func enumValues(format string) ([]string, bool) {
	idx := strings.Index(format, "enum:")
	if idx < 0 {
		return nil, false
	}
	return strings.Split(format[idx+5:], "|"), true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func valuesAt(node any, segs []string) []any {
	seg := segs[0]
	isList := strings.HasSuffix(seg, "[]")
	name := strings.TrimSuffix(seg, "[]")
	m, ok := node.(map[string]any)
	if !ok {
		return nil
	}
	child, ok := m[name]
	if !ok {
		return nil
	}
	if isList {
		list, ok := child.([]any)
		if !ok {
			return nil
		}
		var out []any
		for _, elem := range list {
			out = append(out, valuesAt(elem, segs[1:])...)
		}
		return out
	}
	if len(segs) > 1 {
		return valuesAt(child, segs[1:])
	}
	if list, ok := child.([]any); ok {
		return list
	}
	return []any{child}
}
