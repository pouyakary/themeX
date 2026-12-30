package main

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

//go:embed template/theme.yml
var themeTemplate string

// initProject writes a starter theme.yml and returns its path. It never replaces
// an existing one.
func initProject(folder string) (string, error) {
	if strings.HasPrefix(folder, "-") {
		return "", fmt.Errorf("%q is not a project name", folder)
	}
	dir, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	if !isProject(dir) {
		// Such as the current folder, when there is no name.
		if _, err := os.Stat(dir); err == nil {
			return "", fmt.Errorf("%s exists and is not a .themex folder, give the project another name, such as: themex init my-theme.themex", dir)
		}
		dir += ".themex"
	}

	theme, err := starterTheme(projectTitle(dir))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "theme.yml")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("%s already exists", path)
	}
	if err != nil {
		return "", err
	}
	_, err = file.WriteString(theme)
	return path, errors.Join(err, file.Close())
}

func starterTheme(title string) (string, error) {
	t, err := template.New("theme.yml").Parse(themeTemplate)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	err = t.Execute(&b, struct{ Title, DarkID, LightID string }{
		strings.ReplaceAll(title, "'", "''"), newUUID(), newUUID(), // the title is in single quotes
	})
	return b.String(), err
}

// projectTitle turns my-theme.themex into My Theme.
func projectTitle(dir string) string {
	name := filepath.Base(dir)
	name = strings.TrimSuffix(name, filepath.Ext(name))
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || unicode.IsSpace(r) })
	for i, word := range words {
		first, size := utf8.DecodeRuneInString(word)
		words[i] = string(unicode.ToUpper(first)) + word[size:]
	}
	if len(words) == 0 {
		return "My Theme"
	}
	return strings.Join(words, " ")
}

// newUUID returns a random (version 4) UUID. VS Code remembers the selected theme
// by it, so two projects must not share one.
func newUUID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0F | 0x40
	b[8] = b[8]&0x3F | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
