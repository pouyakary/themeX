package encoding

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseYAML(t *testing.T) {
	type tree = map[string]any
	for _, c := range []struct {
		name, yaml string
		want       any
	}{
		{"empty", "\n# only a comment\n", nil},
		{"values", "a: text\nb: yes\nc: FALSE\nd: 111111\ne: ~\nf: \"yes\"", tree{"a": "text", "b": true, "c": false, "d": "111111", "e": nil, "f": "yes"}},
		{"nesting", "---\na:\n  b:\n    c: d\n  e: f\ng: h", tree{"a": tree{"b": tree{"c": "d"}, "e": "f"}, "g": "h"}},
		{"list", "a:\n  - b\n  - c", tree{"a": []any{"b", "c"}}},
		{"list at the indentation of its key", "a:\n- b\nc: d", tree{"a": []any{"b"}, "c": "d"}},
		{"list of maps", "- a: b\n  c:\n    - d\n-\n  e: f", []any{tree{"a": "b", "c": []any{"d"}}, tree{"e": "f"}}},
		{"empty values", "a:\nb:\n  c:\nd: e", tree{"a": nil, "b": tree{"c": nil}, "d": "e"}},
		{"windows line endings", "a:\r\n  b: c\r\n", tree{"a": tree{"b": "c"}}},
		{"comments", "a: b # c\nd: e#f\ng: '#h' # i\n\"#j\": k", tree{"a": "b", "d": "e#f", "g": "#h", "#j": "k"}},
		{"apostrophe", "a: Kary's theme # note\nb:\n  - it's # note", tree{"a": "Kary's theme", "b": []any{"it's"}}},
		{"colon in text", "a: b:c\n'd: e': \"f: g\"", tree{"a": "b:c", "d: e": "f: g"}},
		{"quotes in a list", "- 'a: b' # c\n- \"d\": e", []any{"a: b", tree{"d": "e"}}},
		{"escapes", `a: "\\n \n \" # \t"` + "\nb: 'it''s # \\n'", tree{"a": "\\n \n \" # \t", "b": `it's # \n`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseYAML([]byte(c.yaml))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, want %#v", got, c.want)
			}
		})
	}
}

func TestParseYAMLErrors(t *testing.T) {
	for _, c := range []struct{ name, yaml, want string }{
		{"no colon", "a: b\n\n# c\nd", `line 4: expected 'key: value', got "d"`},
		{"indentation", "a: b\n  c: d", "line 2: unexpected indentation"},
		{"indentation in a list", "a:\n  - b\n    - c", "line 3: unexpected indentation"},
		{"less indentation than the start", "  a: b\nc: d", `line 2: "c: d" does not belong`},
		{"list after keys", "a: b\n- c", `line 2: "- c" does not belong`},
		{"misaligned list entry", "-   a: b\n  c: d", `line 2: "c: d" does not belong`},
		{"duplicate key", "a:\n  b: c\n  d: e\n  \"b\": f", `line 4: "b" is set twice`},
		{"flow list", "a: [b, c]", `line 1: values that start with "[" are not supported`},
		{"flow map in a list", "a:\n  - {b: c}", `line 2: values that start with "{"`},
		{"block text", "a: |\n  b", `line 1: values that start with "|"`},
		{"alias", "- *a", `line 1: values that start with "*"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ParseYAML([]byte(c.yaml)); err == nil || !strings.HasPrefix(err.Error(), c.want) {
				t.Errorf("got error %v, want %s", err, c.want)
			}
		})
	}
}
