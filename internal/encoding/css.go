package encoding

import (
	"fmt"
	"strings"
)

type CSS struct {
	Header []string // lines of the comment at the top
	Rules  []CSSRule
}

type CSSRule struct {
	Comment      string // optional
	Selector     string
	Declarations []CSSDeclaration
}

// CSSDeclaration is a property and its value.
type CSSDeclaration [2]string

func (c CSS) Encode() []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "/*\n * %s\n */\n", strings.Join(c.Header, "\n * "))
	for _, r := range c.Rules {
		b.WriteString("\n")
		if r.Comment != "" {
			fmt.Fprintf(&b, "/* %s */\n", r.Comment)
		}
		fmt.Fprintf(&b, "%s {\n", r.Selector)
		for _, d := range r.Declarations {
			fmt.Fprintf(&b, "  %s: %s;\n", d[0], d[1])
		}
		b.WriteString("}\n")
	}
	return []byte(b.String())
}
