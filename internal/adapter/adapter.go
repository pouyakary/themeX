// Package adapter holds what the adapters share. An adapter maps a theme's
// palettes to the files of one target. It does not read, write or print.
package adapter

import (
	"fmt"
	"path"
	"strings"

	"themex/internal/encoding"
)

type Adapter interface {
	// Name is the target's folder in builds/ and the name of its overlay.
	Name() string
	// About says which versions of the target the output is for.
	About() string
	// Build can only fail on what the overlay asks for.
	Build(*Theme) (Result, error)
}

type Result struct {
	Files []File
	// Warnings can have details on the lines after the first.
	Warnings []string
}

type File struct {
	Path string // relative to the target's folder, with forward slashes
	Data []byte
}

func (r *Result) Add(path string, data []byte) {
	r.Files = append(r.Files, File{path, data})
}

func (r *Result) AddJSON(file string, v any) error {
	data, err := encoding.EncodeJSON(v)
	if err != nil {
		return fmt.Errorf("marshaling %s: %w", path.Base(file), err)
	}
	r.Add(file, data)
	return nil
}

func Slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteRune('-')
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
