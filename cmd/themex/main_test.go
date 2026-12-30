package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from the current output")

// Each target has one golden file, with everything it writes one after another.
func TestGolden(t *testing.T) {
	dir, project := copySample(t)
	if code, _, stderr := execute(t, project); code != 0 {
		t.Fatalf("build returned %d: %s", code, stderr)
	}

	for _, a := range adapters {
		got := joinFiles(t, os.DirFS(filepath.Join(dir, "builds", a.Name())))
		golden := "testdata/golden/" + a.Name() + ".txt"
		if *update {
			writeTestFile(t, golden, got)
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s differs, first in %s (accept with: go test ./cmd/themex -update)", golden, firstDifference(got, string(want)))
		}
	}
}

func TestArguments(t *testing.T) {
	version = "1.2.3-test"
	t.Cleanup(func() { version = "dev" })
	const help = "themex test [folder]"

	for _, c := range []struct {
		args           []string
		code           int
		stdout, stderr string
	}{
		{nil, 0, help, ""},
		{[]string{"--help"}, 0, help, ""},
		{[]string{"-h"}, 0, help, ""},
		{[]string{"--version"}, 0, version, ""},
		{[]string{"typo"}, 1, "", "typo is not a command or a folder"},
		{[]string{"a", "b"}, 1, "", `unexpected argument "b"`},
		{[]string{"test", "a", "b"}, 1, "", `unexpected argument "b"`},
		{[]string{"init", "a", "b"}, 1, "", `unexpected argument "b"`},
	} {
		code, stdout, stderr := execute(t, c.args...)
		if code != c.code || !strings.Contains(stdout, c.stdout) || !strings.Contains(stderr, c.stderr) {
			t.Errorf("themex %q returned %d\nstdout: %s\nstderr: %s", c.args, code, stdout, stderr)
		}
		if (stderr != "") != (code != 0) {
			t.Errorf("themex %q returned %d, but stderr is %q", c.args, code, stderr)
		}
	}
}

func TestVersionListsAdapters(t *testing.T) {
	info := versionInfo()
	for _, a := range adapters {
		if !strings.Contains(info, a.Name()) || !strings.Contains(info, a.About()) {
			t.Errorf("%s is missing: %q", a.Name(), info)
		}
	}
}

// Only an explicit folder builds, so that a bare themex never writes anything.
func TestCurrentFolder(t *testing.T) {
	dir, project := copySample(t)
	changeFolder(t, project)

	for _, c := range []struct {
		args   []string
		stdout string
		builds bool
	}{
		{nil, "themex <folder>", false},
		{[]string{"test"}, "test: passed", false},
		{[]string{"."}, "wrote", true},
	} {
		code, stdout, stderr := execute(t, c.args...)
		if code != 0 || !strings.Contains(stdout, c.stdout) {
			t.Errorf("themex %q returned %d\nstdout: %s\nstderr: %s", c.args, code, stdout, stderr)
		}
		if built := exists(filepath.Join(dir, "builds")); built != c.builds {
			t.Errorf("themex %q: wrote builds: %v, want %v", c.args, built, c.builds)
		}
	}
}

func TestBox(t *testing.T) {
	want := `
  ┌─── themeX ─────┐
  │                │
  │  one           │
  │                │
  │  twelve chars  │
  │                │
  └────────────────┘
`
	if got := box("one\n\ntwelve chars\n"); got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}

func TestStaticFilesAreCopied(t *testing.T) {
	dir, project := copySample(t)
	writeTestFile(t, filepath.Join(project, "overlays/vscode/icons/file.svg"), "<svg/>")
	if code, _, stderr := execute(t, project); code != 0 {
		t.Fatalf("build returned %d: %s", code, stderr)
	}
	data, err := os.ReadFile(filepath.Join(dir, "builds/vscode/icons/file.svg"))
	if err != nil || string(data) != "<svg/>" {
		t.Errorf("static file was not copied: %q, %v", data, err)
	}
}

// Each target fails in turn, as targets that build must not be written either
// when a later one fails.
func TestFailedBuildWritesNothing(t *testing.T) {
	for target, generated := range map[string]string{
		"vscode":   "package.json",
		"obsidian": "Sample/theme.css",
		"plasma":   "color-schemes/SampleDark.colors",
	} {
		dir, project := copySample(t)
		writeTestFile(t, filepath.Join(project, "overlays", target, generated), "mine")
		want := target + ": static file " + generated + " would replace a generated one"
		for _, args := range [][]string{{project}, {"test", project}} {
			if code, _, stderr := execute(t, args...); code != 1 || !strings.Contains(stderr, want) {
				t.Errorf("%s: themex %q returned %d: %s", target, args, code, stderr)
			}
		}
		if exists(filepath.Join(dir, "builds")) {
			t.Errorf("%s: the failed build wrote files", target)
		}
	}
}

// execute runs themex and returns its exit code and what it printed.
func execute(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Setenv("COLUMNS", "1000") // so that messages are not wrapped
	dir := t.TempDir()
	capture := func(stream **os.File, name string) (read func() string) {
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		original := *stream
		*stream = file
		return func() string {
			*stream = original
			file.Close()
			data, err := os.ReadFile(file.Name())
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
	}
	readOut, readErr := capture(&os.Stdout, "stdout"), capture(&os.Stderr, "stderr")
	code = run(args)
	return code, readOut(), readErr()
}

// copySample returns a copy of the sample project, and the folder it is in.
func copySample(t *testing.T) (dir, project string) {
	t.Helper()
	dir = t.TempDir()
	project = filepath.Join(dir, "sample.themex")
	if err := os.CopyFS(project, os.DirFS("testdata/sample.themex")); err != nil {
		t.Fatal(err)
	}
	return dir, project
}

func changeFolder(t *testing.T, dir string) {
	t.Helper()
	start, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(start) })
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

const fileHeading = "=== "

// joinFiles puts all files in one text, each under a heading with its path.
func joinFiles(t *testing.T, files fs.FS) string {
	t.Helper()
	var all strings.Builder
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		fmt.Fprintf(&all, "%s%s\n%s\n", fileHeading, path, data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all.String()
}

// firstDifference describes where two joined texts, which are not equal, part.
func firstDifference(got, want string) string {
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	file := ""
	for i := 0; ; i++ {
		if i == len(gotLines) || i == len(wantLines) || gotLines[i] != wantLines[i] {
			line := func(lines []string) string {
				if i < len(lines) {
					return lines[i]
				}
				return "the end"
			}
			return fmt.Sprintf("%s:\n got: %s\nwant: %s", file, line(gotLines), line(wantLines))
		}
		if path, ok := strings.CutPrefix(gotLines[i], fileHeading); ok {
			file = path
		}
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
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
