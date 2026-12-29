package main

import (
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the current output")

func TestGolden(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "sample.themex")
	if err := os.CopyFS(project, os.DirFS("testdata/sample.themex")); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{project}); code != 0 {
		t.Fatalf("build returned %d", code)
	}

	built := os.DirFS(filepath.Join(dir, "builds"))
	if *update {
		if err := os.RemoveAll("testdata/golden"); err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS("testdata/golden", built); err != nil {
			t.Fatal(err)
		}
	}

	got, want := readAll(t, built), readAll(t, os.DirFS("testdata/golden"))
	for path := range want {
		if _, ok := got[path]; !ok {
			t.Errorf("%s was not generated", path)
		}
	}
	for path, data := range got {
		if data != want[path] {
			t.Errorf("%s differs from testdata/golden (accept with: go test ./cmd/themex -update)", path)
		}
	}
}

func TestVersionInfo(t *testing.T) {
	info := versionInfo()
	if !strings.HasPrefix(info, "themex "+version+"\n") {
		t.Errorf("the first line is not the version: %q", info)
	}
	for _, a := range adapters {
		if !strings.Contains(info, a.Name()) || !strings.Contains(info, a.About()) {
			t.Errorf("%s is missing: %q", a.Name(), info)
		}
	}
}

func TestStaticFiles(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "sample.themex")
	if err := os.CopyFS(project, os.DirFS("testdata/sample.themex")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(project, "overlays/vscode/icons/file.svg"), "<svg/>")
	if code := run([]string{project}); code != 0 {
		t.Fatalf("build returned %d", code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "builds/vscode/icons/file.svg"))
	if err != nil || string(data) != "<svg/>" {
		t.Errorf("static file was not copied: %q, %v", data, err)
	}

	// A failed build must not leave a partial one behind.
	if err := os.RemoveAll(filepath.Join(dir, "builds")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(project, "overlays/vscode/package.json"), "{}")
	if code := run([]string{project}); code != 1 {
		t.Errorf("a static file that replaces a generated one: build returned %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "builds")); !os.IsNotExist(err) {
		t.Error("the failed build wrote files")
	}
}

func readAll(t *testing.T, files fs.FS) map[string]string {
	t.Helper()
	contents := map[string]string{}
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		contents[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindProject(t *testing.T) {
	dir := t.TempDir()
	mkdir := func(path string) string {
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	one := mkdir("one/a.themex")
	two := filepath.Dir(mkdir("two/a.themex"))
	mkdir("two/b.ThemeX")

	for _, folder := range []string{one, one + "/", filepath.Dir(one)} {
		if got, err := findProject(folder); err != nil || got != one {
			t.Errorf("%s: got %q, %v", folder, got, err)
		}
	}
	for folder, want := range map[string]string{
		two:                        "a.themex, b.ThemeX",
		mkdir("none"):              "no .themex folder",
		filepath.Join(dir, "typo"): "typo is not a command or a folder",
	} {
		if _, err := findProject(folder); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v, want one with %q", folder, err, want)
		}
	}
}

func TestWrap(t *testing.T) {
	got := wrap("one two three\ngit: a, b, c\nmuchTooLongToFit", 12)
	want := "one two\n   three\n     git: a,\n       b, c\n     muchTooLongToFit"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestTestWritesNothing(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "sample.themex"), os.DirFS("testdata/sample.themex")); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"test", dir}); code != 0 {
		t.Errorf("test returned %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "builds")); !os.IsNotExist(err) {
		t.Error("test wrote files")
	}
}
