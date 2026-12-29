// Package encoding reads and writes file formats, and works with the untyped trees
// that come out of them. It knows nothing about colors, themes or targets.
package encoding

import (
	"fmt"
	"strings"
)

// The parser covers the part of YAML that themes use. Values are text, true,
// false or nil, in map[string]any and []any.

type yamlToken struct {
	line   int
	indent int
	text   string
}

func (t yamlToken) errorf(message string, args ...any) error {
	return fmt.Errorf("line %d: %s", t.line, fmt.Sprintf(message, args...))
}

// ParseYAML returns nil for an empty document.
func ParseYAML(data []byte) (any, error) {
	tokens := yamlTokenize(strings.ReplaceAll(string(data), "\r\n", "\n"))
	i := 0
	v, err := yamlParseBlock(tokens, &i)
	if err != nil {
		return nil, err
	}
	return v, yamlExpectEnd(tokens, i)
}

func yamlExpectEnd(tokens []yamlToken, i int) error {
	if i < len(tokens) {
		return tokens[i].errorf("%q does not belong to what comes before it, check its indentation", tokens[i].text)
	}
	return nil
}

func yamlTokenize(s string) []yamlToken {
	var out []yamlToken
	for i, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(yamlStripComment(line), " \t\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || trimmed == "---" || trimmed == "..." {
			continue // blank line or YAML document marker
		}
		text := strings.TrimLeft(line, " ")
		out = append(out, yamlToken{i + 1, len(line) - len(text), text})
	}
	return out
}

func yamlStripComment(s string) string {
	i := yamlFind(s, func(i int) bool {
		return s[i] == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t')
	})
	if i < 0 {
		return s
	}
	return s[:i]
}

func yamlFindColon(s string) int {
	return yamlFind(s, func(i int) bool { return s[i] == ':' && yamlBlankAt(s, i+1) })
}

func yamlBlankAt(s string, i int) bool {
	return i >= len(s) || s[i] == ' ' || s[i] == '\t'
}

// yamlFind returns the first match outside of quotes, or -1. Only a quote at the
// start of a key or value opens a string: the one in `Kary's` is an apostrophe.
func yamlFind(s string, matches func(i int) bool) int {
	var quote byte
	atStart := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '"' && c == '\\', quote == '\'' && strings.HasPrefix(s[i:], "''"):
			i++ // escaped
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case atStart && (c == '"' || c == '\''):
			quote, atStart = c, false
		case matches(i):
			return i
		case c == ' ' || c == '\t':
		case (c == ':' || atStart && c == '-') && yamlBlankAt(s, i+1):
			atStart = true
		default:
			atStart = false
		}
	}
	return -1
}

func yamlParseBlock(tokens []yamlToken, i *int) (any, error) {
	if *i >= len(tokens) {
		return nil, nil
	}
	base := tokens[*i].indent
	if yamlIsListItem(tokens[*i].text) {
		return yamlParseList(tokens, i, base)
	}
	return yamlParseMap(tokens, i, base)
}

func yamlIsListItem(s string) bool {
	return s == "-" || strings.HasPrefix(s, "- ")
}

func yamlParseList(tokens []yamlToken, i *int, indent int) ([]any, error) {
	var out []any
	for *i < len(tokens) {
		t := tokens[*i]
		if t.indent < indent {
			break
		}
		if t.indent > indent {
			return nil, t.errorf("unexpected indentation")
		}
		if !yamlIsListItem(t.text) {
			break
		}

		var content string
		var contentCol int
		if t.text == "-" {
			contentCol = indent + 1
		} else {
			ci := 1
			for ci < len(t.text) && t.text[ci] == ' ' {
				ci++
			}
			content = t.text[ci:]
			contentCol = indent + ci
		}

		*i++

		switch {
		case content == "":
			v, err := yamlParseValue(tokens, i, indent, false)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		case yamlFindColon(content) >= 0:
			sub := []yamlToken{{t.line, contentCol, content}}
			for *i < len(tokens) && tokens[*i].indent > indent {
				sub = append(sub, tokens[*i])
				*i++
			}
			j := 0
			v, err := yamlParseMap(sub, &j, contentCol)
			if err != nil {
				return nil, err
			}
			if err := yamlExpectEnd(sub, j); err != nil {
				return nil, err
			}
			out = append(out, v)
		default:
			v, err := yamlParseScalar(t, content)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
	}
	return out, nil
}

func yamlParseMap(tokens []yamlToken, i *int, indent int) (map[string]any, error) {
	out := map[string]any{}
	for *i < len(tokens) {
		t := tokens[*i]
		if t.indent < indent {
			break
		}
		if t.indent > indent {
			return nil, t.errorf("unexpected indentation")
		}
		if yamlIsListItem(t.text) {
			break
		}
		ci := yamlFindColon(t.text)
		if ci < 0 {
			return nil, t.errorf("expected 'key: value', got %q", t.text)
		}
		key := strings.TrimSpace(t.text[:ci])
		if err := yamlCheckSupported(t, key); err != nil {
			return nil, err
		}
		key = yamlUnquote(key)
		if _, exists := out[key]; exists {
			return nil, t.errorf("%q is set twice", key)
		}
		value := strings.TrimSpace(t.text[ci+1:])
		*i++
		if value == "" {
			v, err := yamlParseValue(tokens, i, indent, true)
			if err != nil {
				return nil, err
			}
			out[key] = v
		} else {
			v, err := yamlParseScalar(t, value)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
	}
	return out, nil
}

// Without this, YAML that the parser does not know would be taken for text.
func yamlCheckSupported(t yamlToken, s string) error {
	if s != "" && strings.Contains("[{|>&*!", s[:1]) {
		return t.errorf("values that start with %q are not supported, put quotes around text", s[:1])
	}
	return nil
}

func yamlParseScalar(t yamlToken, s string) (any, error) {
	if err := yamlCheckSupported(t, s); err != nil {
		return nil, err
	}
	switch strings.ToLower(s) {
	case "true", "yes", "on":
		return true, nil
	case "false", "no", "off":
		return false, nil
	case "null", "~":
		return nil, nil
	}
	return yamlUnquote(s), nil
}

var yamlEscapes = strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\n`, "\n", `\t`, "\t")

func yamlUnquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return yamlEscapes.Replace(s[1 : len(s)-1])
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

// Parses the block that belongs to an empty `key:` or `-`, if there is one.
// YAML lets a list under a key sit at the key's own indentation.
func yamlParseValue(tokens []yamlToken, i *int, indent int, underKey bool) (any, error) {
	if *i >= len(tokens) {
		return nil, nil
	}
	next := tokens[*i]
	if next.indent > indent || underKey && next.indent == indent && yamlIsListItem(next.text) {
		return yamlParseBlock(tokens, i)
	}
	return nil, nil
}
