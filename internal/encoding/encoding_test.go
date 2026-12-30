package encoding

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	base := map[string]any{"a": map[string]any{"x": "1", "y": "2"}, "b": "3", "c": "4", "list": []any{"1"}}
	got := Merge(base, map[string]any{"a": map[string]any{"y": "5"}, "b": map[string]any{"z": "6"}, "c": nil, "list": []any{"2"}})
	want := map[string]any{"a": map[string]any{"x": "1", "y": "5"}, "b": map[string]any{"z": "6"}, "c": "4", "list": []any{"2"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if base["a"].(map[string]any)["y"] != "2" {
		t.Error("the base was changed")
	}
}

func TestFlatten(t *testing.T) {
	got := Flatten(map[string]any{"a": "1", "b": map[string]any{"c": "2", "d": nil}})
	if want := map[string]any{"a": "1", "b.c": "2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWriters(t *testing.T) {
	css := CSS{Header: []string{"One", "Two"}, Rules: []CSSRule{
		{Selector: "a", Declarations: []CSSDeclaration{{"color", "red"}}},
		{Comment: "Note", Selector: "b"},
	}}
	ini := INI{Header: []string{"One"}, Sections: []INISection{
		{Name: "A][B", Entries: []INIEntry{{"key", "value"}}}, {Name: "C"},
	}}
	json, err := EncodeJSON(map[string]any{"a": "b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, got, want string }{
		{"css", string(css.Encode()), "/*\n * One\n * Two\n */\n\na {\n  color: red;\n}\n\n/* Note */\nb {\n}\n"},
		{"ini", string(ini.Encode()), "# One\n\n[A][B]\nkey=value\n\n[C]\n"},
		{"ini without header", string(INI{Sections: ini.Sections[1:]}.Encode()), "[C]\n"},
		{"json", string(json), "{\n    \"a\": \"b\"\n}"},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
}
