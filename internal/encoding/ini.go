package encoding

import (
	"fmt"
	"strings"
)

type INI struct {
	Header   []string // lines of the comment at the top, optional
	Sections []INISection
}

type INISection struct {
	Name    string // KDE nests with "][", as in "Colors:Header][Inactive"
	Entries []INIEntry
}

type INIEntry struct {
	Key   string
	Value string
}

func (f INI) Encode() []byte {
	var b strings.Builder
	for _, line := range f.Header {
		fmt.Fprintf(&b, "# %s\n", line)
	}
	for _, s := range f.Sections {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "[%s]\n", s.Name)
		for _, e := range s.Entries {
			fmt.Fprintf(&b, "%s=%s\n", e.Key, e.Value)
		}
	}
	return []byte(b.String())
}
