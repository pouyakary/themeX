package adapter

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"themex/internal/encoding"
	"themex/internal/themex"
)

// Overlay is the part of a target's overlay that is not about the theme. It is
// up to the adapter what the keys mean.
type Overlay struct {
	Shared   map[string]any
	Variants map[string]map[string]any // by variant name
}

// Only fails on keys that the adapter does not support.
func (o Overlay) Only(shared, variant []string) error {
	if err := onlyKeys(o.Shared, shared); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(o.Variants)) {
		if err := onlyKeys(o.Variants[name], variant); err != nil {
			return fmt.Errorf("theme %q: %w", name, err)
		}
	}
	return nil
}

func onlyKeys(tree map[string]any, supported []string) error {
	for _, key := range slices.Sorted(maps.Keys(tree)) {
		if !slices.Contains(supported, key) {
			return fmt.Errorf("unknown key %q, expected one of: %s", key, strings.Join(supported, ", "))
		}
	}
	return nil
}

// Native returns the colors a variant sets by the target's own keys. The keywords
// are values that stand for no color, so theirs is not set.
func (o Overlay) Native(v *themex.Variant, keywords ...string) (map[string]themex.Color, error) {
	values := map[string]any{}
	for _, tree := range []map[string]any{o.Shared, o.Variants[v.Name]} {
		native, err := encoding.Section(tree, "native")
		if err != nil {
			return nil, err
		}
		maps.Copy(values, native)
	}
	return Colors(v, "native", values, keywords...)
}

// Manifest applies the overlay's manifest to a generated one.
func (o Overlay) Manifest(generated any) (any, error) {
	changes, err := encoding.Section(o.Shared, "manifest")
	if err != nil || len(changes) == 0 {
		return generated, err
	}
	manifest, err := encoding.ToTree(generated)
	if err != nil {
		return nil, err
	}
	return encoding.Merge(manifest, changes), nil
}

// Colors resolves the values of an overlay section. Its name is for errors.
func Colors(v *themex.Variant, section string, values map[string]any, keywords ...string) (map[string]themex.Color, error) {
	resolved := map[string]themex.Color{}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		value, _ := values[key].(string)
		if slices.Contains(keywords, value) {
			resolved[key] = themex.Color{}
			continue
		}
		color, ok := v.Color(value)
		if !ok {
			return nil, fmt.Errorf("theme %q: %s %q: %q is not a hex color or the .name of one", v.Name, section, key, value)
		}
		resolved[key] = color
	}
	return resolved, nil
}
