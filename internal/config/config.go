// Package config reads a .themex folder and hands it to themex: parse the files,
// merge the target's overlay, check the result.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"themex/internal/adapter"
	"themex/internal/encoding"
	"themex/internal/themex"
)

type Project struct {
	dir      string
	tree     map[string]any // theme.yml, with the metadata of project.yml
	theme    themeFile      // the same, decoded
	strict   bool
	overlays map[string]map[string]any // by target
}

// Load reads a project. Overlays may only exist for the given targets.
func Load(dir string, targets []string) (*Project, error) {
	p := &Project{dir: dir, overlays: map[string]map[string]any{}}
	var err error
	if p.tree, err = readYAML(filepath.Join(dir, "theme.yml")); err != nil {
		return nil, err
	}

	// Files written before themeX had schemas do not declare one, and are read as
	// leniently as they were then.
	if _, p.strict = p.tree["schema"]; p.strict {
		if err := encoding.CheckSchema(p.tree, themeV1); err != nil {
			return nil, fmt.Errorf("theme.yml: %w", err)
		}
	}

	project, err := readYAML(filepath.Join(dir, "project.yml"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, key := range keys(metadata{}) {
		switch value := project[key].(type) {
		case string, bool:
			p.tree[key] = fmt.Sprint(value)
		}
	}

	if err := decode(p.tree, &p.theme, p.strict); err != nil {
		return nil, fmt.Errorf("theme.yml: %w", err)
	}
	return p, p.loadOverlays(targets)
}

func (p *Project) loadOverlays(targets []string) error {
	entries, err := os.ReadDir(filepath.Join(p.dir, "overlays"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue // such as .DS_Store
		}
		target, isYAML := strings.CutSuffix(name, ".yml")
		if !slices.Contains(targets, target) || isYAML == entry.IsDir() {
			return fmt.Errorf("overlays/%s: expected <target>.yml or a folder named <target>, where <target> is one of: %s",
				name, strings.Join(targets, ", "))
		}
		if !isYAML {
			continue
		}
		overlay, err := readYAML(filepath.Join(p.dir, "overlays", name))
		if err != nil {
			return err
		}
		if err := encoding.CheckSchema(overlay, overlayV1); err != nil {
			return fmt.Errorf("overlays/%s: %w", name, err)
		}
		p.overlays[target] = overlay
	}
	return nil
}

// StaticFiles returns the files that a target wants copied as they are.
func (p *Project) StaticFiles(target string) ([]adapter.File, error) {
	var static []adapter.File
	files := os.DirFS(filepath.Join(p.dir, "overlays", target))
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if path == "." && errors.Is(err, fs.ErrNotExist) {
			return nil // the folder is optional
		}
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		static = append(static, adapter.File{Path: path, Data: data})
		return nil
	})
	return static, err
}

// Warnings lists the rules that no target can use.
func (p *Project) Warnings() []string {
	var warnings []string
	for _, r := range p.theme.Rules {
		if problem := themex.Rule(r).Problem(); problem != "" {
			warnings = append(warnings, fmt.Sprintf("skipping rule %q (%s)", r.Name, problem))
		}
	}
	return warnings
}

// Check validates theme.yml. Overlays are checked by Target.
func (p *Project) Check() error {
	return p.theme.check(p.strict)
}

// Target resolves the theme for one target, with that target's overlay applied.
func (p *Project) Target(name string) (*adapter.Theme, error) {
	theme, rest := p.theme, adapter.Overlay{}
	if overlay, exists := p.overlays[name]; exists {
		var err error
		if theme, rest, err = p.apply(overlay); err != nil {
			return nil, fmt.Errorf("overlays/%s.yml: %w", name, err)
		}
	}

	folder := filepath.Base(p.dir)
	t := &adapter.Theme{Overlay: rest, Metadata: adapter.Metadata{
		Name:        cmp.Or(theme.Name, folder),
		Title:       cmp.Or(theme.Title, strings.TrimSuffix(folder, filepath.Ext(folder))),
		ID:          theme.ID,
		Version:     theme.Version,
		Author:      theme.Author,
		Description: theme.Description,
		Publisher:   theme.Publisher,
		Repository:  theme.Repository,
		License:     theme.License,
	}}
	for _, entry := range theme.Themes {
		t.Variants = append(t.Variants, entry.resolve(theme.Rules))
	}
	return t, nil
}

func (p *Project) apply(overlay map[string]any) (theme themeFile, rest adapter.Overlay, err error) {
	tree, rest, err := split(overlay)
	if err != nil {
		return theme, rest, err
	}
	var changes themeFile
	if err := decode(tree, &changes, true); err != nil {
		return theme, rest, err
	}
	merged, err := merge(p.tree, tree)
	if err != nil {
		return theme, rest, err
	}
	if err := decode(merged, &theme, p.strict); err != nil {
		return theme, rest, err
	}
	if err := checkChanges(changes, theme); err != nil {
		return theme, rest, err
	}
	return theme, rest, theme.check(p.strict)
}

func readYAML(path string) (map[string]any, error) {
	name := filepath.Base(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", name, err)
	}
	raw, err := encoding.ParseYAML(data)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", name, err)
	}
	tree, ok := raw.(map[string]any)
	if !ok && raw != nil {
		return nil, fmt.Errorf("%s must be a mapping", name)
	}
	if tree == nil {
		tree = map[string]any{} // an empty file
	}
	return tree, nil
}
