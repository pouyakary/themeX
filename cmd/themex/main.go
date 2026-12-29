package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"themex/internal/adapter"
	"themex/internal/adapter/obsidian"
	"themex/internal/adapter/plasma"
	"themex/internal/adapter/vscode"
	"themex/internal/config"
)

const (
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorCyan    = "\033[36m"
	colorMagenta = "\033[35m"
	colorReset   = "\033[0m"
)

// version is set at build time through -ldflags.
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		showHelp()
		return 0
	}
	if len(args) == 1 {
		switch args[0] {
		case "--version":
			fmt.Print(versionInfo())
			return 0
		case "--help", "-h":
			showHelp()
			return 0
		}
	}

	initOnly, testOnly := strings.EqualFold(args[0], "init"), strings.EqualFold(args[0], "test")
	if initOnly || testOnly {
		args = args[1:]
	}
	folder := "."
	switch len(args) {
	case 0:
	case 1:
		folder = args[0]
	default:
		report(fmt.Sprintf("unexpected argument %q, see themex --help", args[1]))
		return 1
	}
	if initOnly {
		path, err := initProject(folder)
		if err != nil {
			report(fmt.Sprintf("init failed: %v", err))
			return 1
		}
		print("created " + path)
		return 0
	}
	dir, err := findProject(folder)
	if err != nil {
		report(fmt.Sprintf("%v, see themex --help", err))
		return 1
	}
	return build(dir, testOnly)
}

var adapters = []adapter.Adapter{vscode.Adapter{}, obsidian.Adapter{}, plasma.Adapter{}}

func versionInfo() string {
	var b strings.Builder
	fmt.Fprintf(&b, "themex ver. %s\n\n", version)
	for _, a := range adapters {
		fmt.Fprintf(&b, "%-9s %s\n", a.Name(), a.About())
	}
	return box(b.String())
}

type output struct {
	adapter.Result
	target   string
	variants []adapter.Variant
}

// build only writes the result when it is not a test.
func build(dir string, testOnly bool) int {
	if !testOnly {
		printTitle()
	}

	project, err := load(dir)
	if err != nil {
		report(fmt.Sprintf("loading failed: %v", err))
		return 1
	}
	if err := project.Check(); err != nil {
		report(fmt.Sprintf("validation failed: %v", err))
		return 1
	}
	for _, warning := range project.Warnings() {
		warn(warning)
	}

	// Nothing is written unless every target builds.
	outputs, err := buildTargets(project)
	if err != nil {
		report(fmt.Sprintf("build failed: %v", err))
		return 1
	}
	for _, o := range outputs {
		for _, warning := range o.Warnings {
			warn(o.target + ": " + warning)
		}
	}
	if testOnly {
		print("test: passed.")
		return 0
	}
	for _, o := range outputs {
		if err := write(o, buildsDirectory(dir)); err != nil {
			report(fmt.Sprintf("build failed: %v", err))
			return 1
		}
	}
	return 0
}

func load(dir string) (*config.Project, error) {
	var targets []string
	for _, a := range adapters {
		targets = append(targets, a.Name())
	}
	return config.Load(dir, targets)
}

func buildTargets(project *config.Project) ([]output, error) {
	var outputs []output
	for _, a := range adapters {
		theme, err := project.Target(a.Name())
		if err != nil {
			return nil, err
		}
		result, err := a.Build(theme)
		if err != nil {
			return nil, fmt.Errorf("overlays/%s.yml: %w", a.Name(), err)
		}
		static, err := project.StaticFiles(a.Name())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name(), err)
		}
		if err := addStaticFiles(&result, static); err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name(), err)
		}
		outputs = append(outputs, output{result, a.Name(), theme.Variants})
	}
	return outputs, nil
}

// Static files may add to what an adapter generates, but not replace it.
func addStaticFiles(result *adapter.Result, static []adapter.File) error {
	generated := result.Files
	for _, f := range static {
		if slices.ContainsFunc(generated, func(g adapter.File) bool { return g.Path == f.Path }) {
			return fmt.Errorf("static file %s would replace a generated one", f.Path)
		}
		result.Add(f.Path, f.Data)
	}
	return nil
}

func write(o output, builds string) error {
	dir := filepath.Join(builds, o.target)
	for _, f := range o.Files {
		path := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, f.Data, 0o644); err != nil {
			return err
		}
	}
	for _, v := range o.variants {
		print("built " + v.Name)
	}
	print("wrote " + dir)
	return nil
}

// A `builds/` folder next to the `.themex` folder, not inside it.
func buildsDirectory(dir string) string {
	return filepath.Join(filepath.Dir(dir), "builds")
}

// findProject returns the folder itself when it is a `.themex` one, or else the
// only one in it.
func findProject(folder string) (string, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	if isProject(folder) {
		return folder, nil
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", fmt.Errorf("%s is not a command or a folder", filepath.Base(folder))
	}
	var found []string
	for _, e := range entries {
		if e.IsDir() && isProject(e.Name()) {
			found = append(found, e.Name())
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("no .themex folder in %s", folder)
	case 1:
		return filepath.Join(folder, found[0]), nil
	}
	return "", fmt.Errorf("choose one of the .themex folders: %s", strings.Join(found, ", "))
}

func isProject(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".themex")
}

func report(msg string) {
	fmt.Fprintf(os.Stderr, " %s✕%s %s\n\n", colorRed, colorReset, wrap(msg, termWidth()))
}

func print(msg string) {
	fmt.Printf(" %s✓%s %s\n\n", colorGreen, colorReset, msg)
}

func warn(msg string) {
	fmt.Fprintf(os.Stderr, " %s!%s %s\n\n", colorYellow, colorReset, wrap("warning: "+msg, termWidth()))
}

// wrap breaks a message between words to fit the width, and lines it up after
// the symbol in front of it. Lines after the first are indented as details.
func wrap(msg string, width int) string {
	const symbol = 3 // columns
	var b strings.Builder
	for i, line := range strings.Split(msg, "\n") {
		start, rest := symbol, symbol
		if i > 0 {
			start, rest = symbol+2, symbol+4
			b.WriteString("\n" + strings.Repeat(" ", start))
		}
		column := start
		for j, word := range strings.Split(line, " ") {
			length := utf8.RuneCountInString(word)
			if j > 0 && column+1+length > width {
				b.WriteString("\n" + strings.Repeat(" ", rest))
				column = rest
			} else if j > 0 {
				b.WriteString(" ")
				column++
			}
			b.WriteString(word)
			column += length
		}
	}
	return b.String()
}

func printTitle() {
	w := termWidth()
	line := strings.Repeat("─", w)
	fmt.Println(colorCyan + line + colorReset)

	text := " themeX "
	pad := (w - len(text)) / 2
	if pad < 0 {
		pad = 0
	}
	dots := strings.Repeat("•", pad)
	fmt.Printf("%s%s%s%s themeX %s%s%s\n",
		colorMagenta, dots, colorReset, colorReset, colorReset, dots, colorReset)

	fmt.Println(colorCyan + line + colorReset)
	fmt.Println()
}

func termWidth() int {
	if w := os.Getenv("COLUMNS"); w != "" {
		if n, err := strconv.Atoi(w); err == nil && n > 0 {
			return n
		}
	}
	return 80
}

func showHelp() {
	fmt.Print(box(`themeX builds Visual Studio Code, Obsidian and KDE
Plasma themes from a single definition.

themex init <name>     Create a project to start from
themex <folder>        Build the themes
themex test [folder]   Check them, without writing
themex --version       Print the version and targets

The folder ends in .themex, or has one such folder
in it. Use "." for the current one, which is also
the default for test.

Documentation:
https://github.com/karyfoundation/themeX/wiki`))
}

// box draws a frame around the text, as wide as its longest line.
func box(text string) string {
	const title = "─── themeX "
	lines := strings.Split(strings.TrimSpace(text), "\n")
	width := 0
	for _, line := range lines {
		width = max(width, utf8.RuneCountInString(line))
	}
	inner := width + 4

	var b strings.Builder
	fmt.Fprintf(&b, "\n  ┌%s%s┐\n", title, strings.Repeat("─", inner-utf8.RuneCountInString(title)))
	blank := "  │" + strings.Repeat(" ", inner) + "│\n"
	b.WriteString(blank)
	for _, line := range lines {
		fmt.Fprintf(&b, "  │  %-*s  │\n", width, line)
	}
	b.WriteString(blank)
	fmt.Fprintf(&b, "  └%s┘\n", strings.Repeat("─", inner))
	return b.String()
}
