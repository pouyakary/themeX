package config

import (
	"fmt"
	"slices"

	"themex/internal/adapter"
	"themex/internal/encoding"
	"themex/internal/themex"
)

// split separates an overlay into changes to theme.yml, in the same shape, and
// the rest, which is up to the target's adapter.
func split(overlay map[string]any) (map[string]any, adapter.Overlay, error) {
	entries, err := encoding.Sections(overlay, "themes")
	if err != nil {
		return nil, adapter.Overlay{}, err
	}
	changes, shared := partition(overlay, keys(themeFile{}))
	delete(changes, "schema")

	var themes []any
	rest := adapter.Overlay{Shared: shared, Variants: map[string]map[string]any{}}
	for _, entry := range entries {
		change, variant := partition(entry, keys(themeEntry{}))
		themes = append(themes, change)
		name := nameOf(entry)
		rest.Variants[name] = encoding.Merge(rest.Variants[name], variant)
	}
	changes["themes"] = themes
	return changes, rest, nil
}

func partition(tree map[string]any, keys []string) (in, out map[string]any) {
	in, out = map[string]any{}, map[string]any{}
	for key, value := range tree {
		if slices.Contains(keys, key) {
			in[key] = value
		} else {
			out[key] = value
		}
	}
	return in, out
}

// merge applies an overlay's changes to theme.yml. Themes are matched by name and
// rules are appended.
func merge(theme, changes map[string]any) (map[string]any, error) {
	merged := encoding.Merge(theme, changes)
	merged["rules"] = slices.Concat(listOf(theme["rules"]), listOf(changes["rules"]))

	themes := slices.Clone(listOf(theme["themes"]))
	for i, change := range listOf(changes["themes"]) {
		change := change.(map[string]any)
		name := nameOf(change)
		index := slices.IndexFunc(themes, func(item any) bool {
			theme, ok := item.(map[string]any)
			return ok && nameOf(theme) == name
		})
		if index < 0 {
			return nil, fmt.Errorf("themes[%d]: no theme in theme.yml is named %q", i, name)
		}
		themes[index] = encoding.Merge(themes[index].(map[string]any), change)
	}
	merged["themes"] = themes
	return merged, nil
}

func listOf(value any) []any {
	list, _ := value.([]any)
	return list
}

func nameOf(theme map[string]any) string {
	if theme["name"] == nil {
		return ""
	}
	return fmt.Sprint(theme["name"])
}

// checkChanges holds an overlay to the strict rules, even when theme.yml has no
// schema.
func checkChanges(changes, merged themeFile) error {
	for i, change := range changes.Themes {
		index := slices.IndexFunc(merged.Themes, func(t themeEntry) bool { return t.Name == change.Name })
		if err := change.checkValues(merged.Themes[index].Colors); err != nil {
			return fmt.Errorf("themes[%d]: %w", i, err)
		}
	}
	for i, r := range changes.Rules {
		if r.Name == "" {
			return fmt.Errorf("rules[%d]: missing 'name'", i)
		}
		if problem := themex.Rule(r).Problem(); problem != "" {
			return fmt.Errorf("rules[%d]: %s", i, problem)
		}
	}
	for _, t := range merged.Themes {
		if err := checkColors(t.Colors, ruleColors(changes.Rules)); err != nil {
			return fmt.Errorf("theme %q: %w", t.Name, err)
		}
	}
	return nil
}
