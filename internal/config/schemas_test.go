package config

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const schemaFolder = "../../schemas"

// The JSON schemas are for editors and written by hand, so they have to know the
// same keys as the structs.
func TestThemeSchema(t *testing.T) {
	compareSchema(t, "theme.v1.json", "#", reflect.TypeFor[themeFile]())
}

func TestOverlaySchema(t *testing.T) {
	compareSchema(t, "overlay.v1.json", "#", reflect.TypeFor[themeFile](), "manifest", "native", "vscode")
	compareSchema(t, "overlay.v1.json", "#/definitions/theme", reflect.TypeFor[themeEntry](), "id", "label", "native")
}

func TestSchemaVersions(t *testing.T) {
	for file, want := range map[string]string{"theme.v1.json": themeV1, "overlay.v1.json": overlayV1} {
		_, node := lookupSchema(t, file, "#/properties/schema")
		if node["const"] != want {
			t.Errorf("%s: schema is %v, want %s", file, node["const"], want)
		}
	}
}

// compareSchema checks a struct and the ones in it. The extra keys are those that
// an overlay leaves to the adapter.
func compareSchema(t *testing.T, file, path string, of reflect.Type, extra ...string) {
	t.Helper()
	file, node := lookupSchema(t, file, path)
	fields := fieldsOf(reflect.New(of).Elem())
	properties, _ := node["properties"].(map[string]any)

	want := slices.Sorted(slices.Values(append(slices.Collect(maps.Keys(fields)), extra...)))
	if got := slices.Sorted(maps.Keys(properties)); !slices.Equal(got, want) {
		t.Errorf("%s%s has the keys %v, want %v", file, path, got, want)
	}
	for key, field := range fields {
		inner, next := field.Type(), path+"/properties/"+key
		if inner.Kind() == reflect.Slice && inner.Elem().Kind() == reflect.Struct {
			inner, next = inner.Elem(), next+"/items"
		}
		// The variants of an overlay have keys of their own.
		if inner.Kind() == reflect.Struct && !(len(extra) > 0 && key == "themes") {
			compareSchema(t, file, next, inner)
		}
	}
}

// lookupSchema follows references on the way, also to the other file.
func lookupSchema(t *testing.T, file, path string) (string, map[string]any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(schemaFolder, file))
	if err != nil {
		t.Fatal(err)
	}
	var node map[string]any
	if err := json.Unmarshal(data, &node); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	parts := strings.Split(path, "/")[1:]
	for i, part := range parts {
		next, ok := node[part].(map[string]any)
		if !ok {
			t.Fatalf("%s%s does not exist", file, path)
		}
		node = next
		target, isReference := node["$ref"].(string)
		if all, ok := node["allOf"].([]any); ok {
			target, isReference = all[0].(map[string]any)["$ref"].(string)
		}
		if isReference {
			to, fragment, _ := strings.Cut(target, "#")
			if to == "" {
				to = file
			}
			return lookupSchema(t, to, strings.Join(append([]string{"#" + fragment}, parts[i+1:]...), "/"))
		}
	}
	return file, node
}
