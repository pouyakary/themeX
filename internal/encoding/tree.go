package encoding

import (
	"fmt"
	"maps"
)

// Merge puts one tree over another, without changing either. Sections are merged
// by key, anything else is replaced. A key without a value counts as not set.
func Merge(base, top map[string]any) map[string]any {
	merged := map[string]any{}
	maps.Copy(merged, base)
	for key, value := range top {
		if value == nil {
			continue
		}
		section, isSection := value.(map[string]any)
		existing, exists := merged[key].(map[string]any)
		if isSection && exists {
			merged[key] = Merge(existing, section)
		} else {
			merged[key] = value
		}
	}
	return merged
}

// Flatten returns the values in a tree by path, such as "sidebar.text". It leaves
// out keys without a value.
func Flatten(tree map[string]any) map[string]any {
	flat := map[string]any{}
	for key, value := range tree {
		if section, ok := value.(map[string]any); ok {
			for path, value := range Flatten(section) {
				flat[key+"."+path] = value
			}
		} else if value != nil {
			flat[key] = value
		}
	}
	return flat
}

// Section returns the section under a key, or nil when it is not set.
func Section(tree map[string]any, key string) (map[string]any, error) {
	section, ok := tree[key].(map[string]any)
	if !ok && tree[key] != nil {
		return nil, fmt.Errorf("%q must be a section with keys", key)
	}
	return section, nil
}

// Sections returns the list of sections under a key, or nil when it is not set.
func Sections(tree map[string]any, key string) ([]map[string]any, error) {
	items, ok := tree[key].([]any)
	if !ok && tree[key] != nil {
		return nil, fmt.Errorf("%q must be a list", key)
	}
	var sections []map[string]any
	for i, item := range items {
		section, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("\"%s[%d]\" must be a section with keys", key, i)
		}
		sections = append(sections, section)
	}
	return sections, nil
}

// CheckSchema reports whether a file or section declares the supported format.
func CheckSchema(tree map[string]any, supported string) error {
	schema, declared := tree["schema"]
	if !declared {
		return fmt.Errorf("missing 'schema', expected %q", supported)
	}
	if schema != supported {
		return fmt.Errorf("unsupported schema %q, expected %q", fmt.Sprint(schema), supported)
	}
	return nil
}
