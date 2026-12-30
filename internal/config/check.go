package config

import (
	"fmt"
	"maps"
	"slices"

	"themex/internal/themex"
)

// check validates a theme. Colors are only checked when it is strict, as they
// have a fallback.
func (f themeFile) check(strict bool) error {
	for _, required := range []struct{ key, value string }{
		{"version", f.Version},
		{"author", f.Author},
		{"description", f.Description},
	} {
		if required.value == "" {
			return fmt.Errorf("missing '%s'", required.key)
		}
	}
	if len(f.Themes) == 0 {
		return fmt.Errorf("no 'themes' defined")
	}
	names := map[string]bool{}
	for i, t := range f.Themes {
		if t.Name == "" {
			return fmt.Errorf("theme %d: missing 'name'", i)
		}
		if names[t.Name] {
			return fmt.Errorf("theme %d: another theme is also named %q", i, t.Name)
		}
		names[t.Name] = true
		if t.Settings.Background == "" {
			return fmt.Errorf("theme %q: missing 'settings.background'", t.Name)
		}
		if t.Settings.Foreground == "" {
			return fmt.Errorf("theme %q: missing 'settings.foreground'", t.Name)
		}
		if strict {
			if err := t.checkValues(t.Colors); err != nil {
				return fmt.Errorf("theme %q: %w", t.Name, err)
			}
			if err := checkColors(t.Colors, ruleColors(f.Rules)); err != nil {
				return fmt.Errorf("theme %q: %w", t.Name, err)
			}
		}
	}
	for i, r := range f.Rules {
		if r.Name == "" {
			return fmt.Errorf("rule %d: missing 'name'", i)
		}
	}
	return nil
}

// checkValues checks what an entry sets. Its colors may refer to the given named
// colors.
func (t themeEntry) checkValues(named map[string]string) error {
	for _, base := range []struct{ key, value string }{{"baseColor", t.BaseColor}, {"style", t.Style}} {
		if _, ok := themex.ParseMode(base.value); !ok && base.value != "" {
			return fmt.Errorf("%q must be light or dark, not %q", base.key, base.value)
		}
	}
	// Named colors cannot refer to each other.
	for _, name := range slices.Sorted(maps.Keys(t.Colors)) {
		if _, ok := themex.ParseColor(t.Colors[name]); !ok {
			return fmt.Errorf("\"colors.%s\": %q is not a hex color", name, t.Colors[name])
		}
	}
	values := texts(t.Settings, "settings")
	maps.Copy(values, texts(t.Interface, "interface"))
	return checkColors(named, values)
}

func ruleColors(rules []ruleEntry) map[string]string {
	values := map[string]string{}
	for i, r := range rules {
		values[fmt.Sprintf("rules[%d].color", i)] = r.Color
	}
	return values
}

// checkColors reports the first value that is neither empty nor a color.
func checkColors(named, values map[string]string) error {
	for _, path := range slices.Sorted(maps.Keys(values)) {
		if values[path] == "" {
			continue
		}
		if _, ok := themex.Lookup(named, values[path]); !ok {
			return fmt.Errorf("%q: %q is not a hex color or the .name of one", path, values[path])
		}
	}
	return nil
}
