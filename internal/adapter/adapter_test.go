package adapter

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Adapters only know the resolved theme: never where it came from, nor each
// other. themex and encoding are generic, so they know nothing of the rest, and
// config does not know any target.
func TestImports(t *testing.T) {
	checkImports(t, ".", "themex/internal/themex", "themex/internal/adapter", "themex/internal/encoding")
	checkImports(t, "../config", "themex/internal/themex", "themex/internal/adapter", "themex/internal/encoding")
	checkImports(t, "../themex")
	checkImports(t, "../encoding")
}

func checkImports(t *testing.T, dir string, allowed ...string) {
	t.Helper()
	checked := 0
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked++
		for _, spec := range file.Imports {
			name, _ := strconv.Unquote(spec.Path.Value)
			if strings.HasPrefix(name, "themex/") && !slices.Contains(allowed, name) {
				t.Errorf("%s imports %s", path, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Errorf("found no files to check in %s", dir)
	}
}
