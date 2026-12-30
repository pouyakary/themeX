package config

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// decode fills a struct, by its `yaml` tags, from a tree that encoding.ParseYAML returned.
// A key without a value counts as not set. When it is not strict, unknown keys
// and values of the wrong kind are ignored.
func decode(tree map[string]any, into any, strict bool) error {
	return decoder{strict}.decode(tree, reflect.ValueOf(into).Elem(), "")
}

// keys are the ones that decode knows for a struct.
func keys(of any) []string {
	return slices.Sorted(maps.Keys(fieldsOf(reflect.ValueOf(of))))
}

// texts are the text fields of a struct and of the structs in it, by path.
func texts(of any, path string) map[string]string {
	values := map[string]string{}
	for key, field := range fieldsOf(reflect.ValueOf(of)) {
		switch field.Kind() {
		case reflect.Struct:
			maps.Copy(values, texts(field.Interface(), join(path, key)))
		case reflect.String:
			values[join(path, key)] = field.String()
		}
	}
	return values
}

type decoder struct {
	strict bool
}

func (d decoder) decode(raw any, into reflect.Value, path string) error {
	if raw == nil {
		return nil
	}
	switch into.Kind() {
	case reflect.String, reflect.Bool:
		if !setScalar(into, raw, d.strict) {
			return d.mismatch(path, into.Kind())
		}
	case reflect.Struct:
		return d.decodeStruct(raw, into, path)
	case reflect.Map:
		return d.decodeMap(raw, into, path)
	case reflect.Slice:
		return d.decodeSlice(raw, into, path)
	default:
		panic("config: no decoding for " + into.Kind().String())
	}
	return nil
}

func (d decoder) decodeStruct(raw any, into reflect.Value, path string) error {
	section, ok := raw.(map[string]any)
	if !ok {
		return d.mismatch(path, into.Kind())
	}
	fields := fieldsOf(into)
	for _, key := range slices.Sorted(maps.Keys(section)) {
		field, known := fields[key]
		if !known {
			if d.strict {
				return fmt.Errorf("unknown key %q", join(path, key))
			}
			continue
		}
		if err := d.decode(section[key], field, join(path, key)); err != nil {
			return err
		}
	}
	return nil
}

func (d decoder) decodeMap(raw any, into reflect.Value, path string) error {
	section, ok := raw.(map[string]any)
	if !ok {
		return d.mismatch(path, into.Kind())
	}
	into.Set(reflect.MakeMap(into.Type()))
	for _, key := range slices.Sorted(maps.Keys(section)) {
		value := reflect.New(into.Type().Elem()).Elem()
		if err := d.decode(section[key], value, join(path, key)); err != nil {
			return err
		}
		into.SetMapIndex(reflect.ValueOf(key), value)
	}
	return nil
}

func (d decoder) decodeSlice(raw any, into reflect.Value, path string) error {
	items, ok := raw.([]any)
	if !ok {
		return d.mismatch(path, into.Kind())
	}
	for i, item := range items {
		value := reflect.New(into.Type().Elem()).Elem()
		if err := d.decode(item, value, fmt.Sprintf("%s[%d]", path, i)); err != nil {
			return err
		}
		into.Set(reflect.Append(into, value))
	}
	return nil
}

func (d decoder) mismatch(path string, want reflect.Kind) error {
	if !d.strict {
		return nil
	}
	expected := map[reflect.Kind]string{
		reflect.String: "text (put quotes around words like yes and true)",
		reflect.Bool:   "true or false",
		reflect.Struct: "a section with keys",
		reflect.Map:    "a section with keys",
		reflect.Slice:  "a list",
	}[want]
	return fmt.Errorf("%q must be %s", path, expected)
}

func setScalar(into reflect.Value, raw any, strict bool) bool {
	switch value := raw.(type) {
	case string:
		if into.Kind() == reflect.String {
			into.SetString(value)
			return true
		}
		if !strict {
			into.SetBool(strings.EqualFold(value, "true") || strings.EqualFold(value, "yes"))
			return true
		}
	case bool:
		if into.Kind() == reflect.Bool {
			into.SetBool(value)
			return true
		}
		if !strict {
			into.SetString(fmt.Sprint(value))
			return true
		}
	}
	return false
}

// The fields of a struct by YAML key, including those of embedded structs.
func fieldsOf(v reflect.Value) map[string]reflect.Value {
	fields := map[string]reflect.Value{}
	for i := range v.NumField() {
		if v.Type().Field(i).Anonymous {
			maps.Copy(fields, fieldsOf(v.Field(i)))
			continue
		}
		fields[v.Type().Field(i).Tag.Get("yaml")] = v.Field(i)
	}
	return fields
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}
