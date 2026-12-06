package config

import (
	"reflect"
	"strings"
)

// Param — проекция поля типа для генерации таблиц дока 12 и примера конфига.
type Param struct {
	SQ       string
	Key      string
	Question string
	Format   string
	Default  string
	HasDefault bool
	Who      string
	Req      string // "" | cross | optional
	Group    byte
	typ      reflect.Type
}

func Registry() []Param {
	var out []Param
	walk(reflect.TypeOf(Config{}), "", &out)
	return out
}

func walk(t reflect.Type, prefix string, out *[]Param) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name := strings.Split(f.Tag.Get("yaml"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		key := name
		if prefix != "" {
			key = prefix + "." + name
		}
		ft := f.Type
		if ft.Kind() == reflect.Slice {
			ft = ft.Elem()
			if ft.Kind() == reflect.Struct {
				key += "[]"
			}
		}
		if sq := f.Tag.Get("sq"); sq != "" {
			_, hasDefault := f.Tag.Lookup("default")
			*out = append(*out, Param{
				SQ:         sq,
				Key:        key,
				Question:   f.Tag.Get("q"),
				Format:     f.Tag.Get("fmt"),
				Default:    f.Tag.Get("default"),
				HasDefault: hasDefault,
				Who:        f.Tag.Get("who"),
				Req:        f.Tag.Get("req"),
				Group:      sq[3],
				typ:        f.Type,
			})
		}
		if ft.Kind() == reflect.Struct && !leafStruct(ft) {
			walk(ft, key, out)
		}
	}
}

func leafStruct(t reflect.Type) bool {
	switch t {
	case reflect.TypeOf(Ack{}), reflect.TypeOf(RiskAck{}), reflect.TypeOf(Principal{}):
		return true
	}
	return false
}
