package vscode

import (
	"fmt"
	"maps"
	"slices"

	"themex/internal/adapter"
	"themex/internal/encoding"
	"themex/internal/themex"
)

const rolesV1 = "themex/vscode/v1"

// roles returns the colors that the overlay's `vscode` section gives to roles, by
// variant name. Whether a role exists is up to addDefaults.
func roles(t *adapter.Theme) (map[string]map[string]themex.Color, error) {
	section, err := encoding.Section(t.Overlay.Shared, "vscode")
	if section == nil || err != nil {
		return nil, err
	}
	if err := encoding.CheckSchema(section, rolesV1); err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}

	own := adapter.Overlay{Shared: section, Variants: map[string]map[string]any{}}
	entries, err := encoding.Sections(section, "themes")
	if err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}
	for i, entry := range entries {
		name, _ := entry["name"].(string)
		if !slices.ContainsFunc(t.Variants, func(v adapter.Variant) bool { return v.Name == name }) {
			return nil, fmt.Errorf("vscode.themes[%d]: no theme in theme.yml is named %q", i, name)
		}
		own.Variants[name] = encoding.Merge(own.Variants[name], entry)
	}
	if err := own.Only([]string{"schema", "roles", "themes"}, []string{"name", "roles"}); err != nil {
		return nil, fmt.Errorf("vscode: %w", err)
	}

	resolved := map[string]map[string]themex.Color{}
	for i := range t.Variants {
		v := &t.Variants[i].Variant
		values := map[string]any{}
		for _, tree := range []map[string]any{own.Shared, own.Variants[v.Name]} {
			section, err := encoding.Section(tree, "roles")
			if err != nil {
				return nil, fmt.Errorf("vscode: %w", err)
			}
			maps.Copy(values, encoding.Flatten(section))
		}
		if resolved[v.Name], err = adapter.Colors(v, "vscode role", values); err != nil {
			return nil, err
		}
	}
	return resolved, nil
}
