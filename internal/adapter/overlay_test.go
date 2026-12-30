package adapter

import (
	"maps"
	"strings"
	"testing"

	"themex/internal/themex"
)

func testVariant() *themex.Variant {
	v := themex.Definition{Name: "Dark", Mode: themex.Dark, Colors: map[string]string{"red": "ff0000"}}.Resolve()
	return &v
}

func color(s string) themex.Color {
	c, _ := themex.ParseColor(s)
	return c
}

func TestNative(t *testing.T) {
	o := Overlay{
		Shared:   map[string]any{"native": map[string]any{"shared": ".red", "both": ".red", "kept": "keyword"}},
		Variants: map[string]map[string]any{"Dark": {"native": map[string]any{"both": "123456"}}, "Light": {"native": map[string]any{"other": ".red"}}},
	}
	got, err := o.Native(testVariant(), "keyword")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]themex.Color{"shared": color("ff0000"), "both": color("123456"), "kept": {}}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if _, err := o.Native(testVariant()); err == nil || !strings.Contains(err.Error(), `native "kept": "keyword"`) {
		t.Errorf("a keyword of another target: %v", err)
	}
	for _, value := range []any{".rde", nil, true, map[string]any{}} {
		o := Overlay{Shared: map[string]any{"native": map[string]any{"a": value}}}
		if _, err := o.Native(testVariant()); err == nil {
			t.Errorf("accepted as a color: %v", value)
		}
	}
	if _, err := (Overlay{Shared: map[string]any{"native": "text"}}).Native(testVariant()); err == nil {
		t.Error("accepted text as a section")
	}
}

func TestOnly(t *testing.T) {
	o := Overlay{Shared: map[string]any{"a": nil}, Variants: map[string]map[string]any{"Dark": {"b": nil}}}
	if err := o.Only([]string{"a"}, []string{"b"}); err != nil {
		t.Error(err)
	}
	if err := o.Only([]string{"b"}, []string{"b"}); err == nil || !strings.Contains(err.Error(), `unknown key "a"`) {
		t.Errorf("shared key: %v", err)
	}
	if err := o.Only([]string{"a"}, []string{"a"}); err == nil || !strings.Contains(err.Error(), `theme "Dark": unknown key "b"`) {
		t.Errorf("variant key: %v", err)
	}
}
