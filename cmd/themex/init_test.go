package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A new project has to build for every target, without anything to fix first.
func TestInitBuilds(t *testing.T) {
	for name, title := range map[string]string{
		"my-theme":        "My Theme",
		"my_theme.themex": "My Theme",
		"kary's: #1":      "Kary''s: #1",
		"été":             "Été",
	} {
		folder := filepath.Join(t.TempDir(), name)
		if code, _, stderr := execute(t, "init", folder); code != 0 {
			t.Fatalf("%s: init returned %d: %s", name, code, stderr)
		}
		project := strings.TrimSuffix(folder, ".themex") + ".themex"
		data, err := os.ReadFile(filepath.Join(project, "theme.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "\ntitle: '"+title+"'\n") {
			t.Errorf("%s: the title is not %s", name, title)
		}
		if code, _, stderr := execute(t, project); code != 0 || stderr != "" {
			t.Errorf("%s: build returned %d: %s", name, code, stderr)
		}
	}
}

func TestInitInCurrentFolder(t *testing.T) {
	project := filepath.Join(t.TempDir(), "mine.themex")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	changeFolder(t, project)
	if code, _, stderr := execute(t, "init"); code != 0 || !exists("theme.yml") {
		t.Errorf("init returned %d: %s", code, stderr)
	}
}

func TestInitRefuses(t *testing.T) {
	dir := t.TempDir()
	theme := filepath.Join(dir, "mine.themex/theme.yml")
	writeTestFile(t, theme, "mine")
	changeFolder(t, dir)

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"init", "mine"}, "already exists"},
		{[]string{"init"}, "is not a .themex folder"},
		{[]string{"init", "--help"}, "is not a project name"},
	} {
		if code, _, stderr := execute(t, c.args...); code != 1 || !strings.Contains(stderr, c.want) {
			t.Errorf("themex %q returned %d: %s", c.args, code, stderr)
		}
	}
	if data, err := os.ReadFile(theme); err != nil || string(data) != "mine" {
		t.Errorf("the existing theme was changed: %q, %v", data, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("a refused init created files: %v, %v", entries, err)
	}
}

func TestNewUUID(t *testing.T) {
	a, b := newUUID(), newUUID()
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(a) || a == b {
		t.Errorf("got %s and %s", a, b)
	}
}
