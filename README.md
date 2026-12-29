<img src="https://cloud.githubusercontent.com/assets/2157285/17261214/d2ee31f4-55e9-11e6-9e8e-4980ffe43c68.png" width="100" />

**The Universal Color Scheme Generator**

## What is this?

When you're writing a color scheme you end up having some concerns:

- There are many editors to support.
- You have to develop both for **Light** and **Dark**. The only difference between
  light and dark is the tone of the colors — why not define both in one place
  and let the software generate the rest?
- Colors defined by you are not always rendered correctly — some editors apply
  their own filters on top of your theme ([see this VSCode issue](https://github.com/Microsoft/vscode/issues/9629)).
  themeX bypasses this by adjusting colors at generation time so they render
  exactly as you intended.

themeX solves all of that. You define a theme **once**, alongside both its
**dark** and **light** variants, and themeX compiles it into the format your
editor actually wants.

This is the **second-generation** implementation. The original was a Node /
TypeScript project. This one is a **single static Go binary** with **zero
runtime dependencies** and **zero build dependencies** (just the Go standard
library). It targets **Visual Studio Code**, **Obsidian** and **KDE Plasma**;
the original plugin ("adaptor") architecture was removed in favor of one builder
per target.

## How to get it

### From source

```bash
git clone https://github.com/karyfoundation/themeX.git
cd themeX
make
sudo make install
```

That installs `themex` to `/usr/local/bin/themex`. To install elsewhere:

```bash
make install PREFIX=$HOME/.local      # no sudo needed
```

### With Homebrew

On macOS or Linux, this builds the latest `master` from source:

```bash
brew tap khashayardanesh/themex https://github.com/KhashayarDanesh/themeX.git
brew install --HEAD khashayardanesh/themex/themex
```

Update it later with `brew upgrade --fetch-HEAD khashayardanesh/themex/themex`.

### With Nix

From a clone of the repository:

```bash
nix run . -- my-theme.themex      # build a theme without installing
nix profile install .             # install themex
nix develop                       # shell with Go and gopls
```

Without flakes, use the derivation in `package.nix` directly:

```nix
pkgs.callPackage ./path/to/themeX/package.nix { }
```

### Requirements

- Go ≥ 1.23.5 (build time only; Homebrew and Nix provide it).
- Nothing at runtime. The binary is fully static.

## Creating a theme project

A themeX project is **just a folder ending in `.themex`** containing two YAML
files:

```
my-theme.themex/
├── theme.yml      # the theme definition (required)
└── project.yml    # extension metadata   (optional)
```

There is no `themex init` in this version — just create the folder and files
yourself:

```bash
mkdir my-theme.themex
cd my-theme.themex
$EDITOR theme.yml
$EDITOR project.yml
```

## `theme.yml`

This is the heart of themeX. It defines your colors, both the dark and light
variants, and the syntax rules shared between them.

```yaml
version: 1.0.0
author: Your Name
description: A cool theme
colorSpaceName: sRGB

themes:
  - name: My Dark Theme
    uuid: 00000000-0000-0000-0000-000000000001
    baseColor: dark
    style: dark
    colors:
      red: FF0000
      green: 00FF00
      blue: 61AFEF
      comment: 6A9955
    settings:
      background: "#1e1e1e"
      foreground: "#d4d4d4"
      caret: "#ffffff"
      invisibles: "#404040"
      lineHighlight: "#2a2a2a"
      selection: "#264f78"
      comment: ".comment"

  - name: My Light Theme
    uuid: 00000000-0000-0000-0000-000000000002
    baseColor: light
    style: light
    colors:
      red: D32F2F
      green: 388E3C
      blue: 1976D2
      comment: 008000
    settings:
      background: "#ffffff"
      foreground: "#000000"
      caret: "#000000"
      invisibles: "#e0e0e0"
      lineHighlight: "#f5f5f5"
      selection: "#add6ff"
      comment: ".comment"

rules:
  - name: Keywords
    scope: keyword
    color: ".blue"
    bold: true
  - name: Strings
    scope: string
    color: ".green"
  - name: Comments
    scopes:
      - comment
      - comment.line
    color: ".comment"
```

### Field reference

**Top level**

| Field | Type | Description |
|-------|------|-------------|
| `version` | string | Theme version. |
| `author` | string | Author name. |
| `description` | string | Theme description. |
| `colorSpaceName` | string (optional) | Recorded in the output. |
| `themes` | list | One entry per variant (dark, light, …). |
| `rules` | list | Shared syntax rules applied to every theme. |

**Each entry in `themes`**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Display name. Used for the output filename and extension label. |
| `uuid` | string | Unique identifier. |
| `baseColor` | string | `dark` or `light`. Controls the fallback color and the generated VS Code `type`. |
| `style` | string | Alias for `baseColor` — kept for backwards compatibility. |
| `colors` | map | Named colors, referenced from rules as `.name`. |
| `settings` | map | Editor chrome colors (see below). |

**`settings`**

| Key | Description |
|-----|-------------|
| `background` | Editor background (required). |
| `foreground` | Default text color (required). |
| `caret` | Cursor color. |
| `invisibles` | Whitespace markers. |
| `lineHighlight` | Current-line highlight. |
| `selection` | Selection background. |
| `comment` | Default color for `comment`-scope tokens. |

**`interface`** (optional, per theme)

Colors for the window around the editor, used by the Obsidian and Plasma builders.
Anything left out falls back to an editor setting or a named color (see
`src/palette.go`). Those builders also expect `red`, `green`, `blue`, `pink` and
`orange` in `colors`.

| Category | Keys | Used for |
|----------|------|----------|
| `window` | `background`, `raised`, `border`, `text`, `mutedText` | Sidebars, windows, toolbars and titles. |
| `highlight` | `background`, `text` | Hovered and selected files, ribbon icons (Obsidian). |
| `statusBar` | `background`, `text` | Status bar (Obsidian). |
| `navigation` | `folder`, `activeTab` | Folder names and the active tab (Obsidian). |

**Each entry in `rules`**

| Field | Type | Description |
|-------|------|-------------|
| `name` | string | Display name. |
| `scope` | string (optional) | Single TextMate scope. |
| `scopes` | list (optional) | Multiple scopes. Use instead of `scope`. |
| `color` | string | Color — hex or `.name`. |
| `bold` | bool (optional) | Render bold. |
| `italic` | bool (optional) | Render italic. |
| `underline` | bool (optional) | Render underlined. |

At least one of `scope` or `scopes` must be present on every rule.

## `project.yml`

Optional. Supplies the metadata wrapped around your theme: the VS Code
**extension** manifest, and the names used by Obsidian and Plasma.

```yaml
name: my-theme                          # extension id (defaults to folder name)
publisher: your-publisher-id            # VS Code marketplace publisher
repository: https://github.com/you/my-theme
title: My Theme                         # Obsidian and Plasma name (defaults to folder name)
id: org.example.mytheme                 # Plasma global theme id prefix
license: GPL-3.0-or-later               # recorded in Obsidian and Plasma output
```

Skip the file entirely if the defaults are fine.

## Colors

A color value in a `rule` or in `settings` can be:

- **A hex color:** `"#61AFEF"`, `"61afef"`, `"#61AFEFFF"`. The leading `#`
  is optional; case is normalized to uppercase in the output.
- **A named reference:** `".blue"` — resolved against `themes[].colors.blue`
  **for that specific variant**. This is how one rule produces a different
  color in the dark and light theme.

If the value can't be resolved (bad hex, unknown name), themeX falls back to
`#FFFFFF` on a dark theme and `#000000` on a light theme.

## Building

From **inside** the `.themex` folder:

```bash
themex
```

Or point at it from anywhere:

```bash
themex path/to/my-theme.themex
```

Both do the same thing. Output goes to a `builds/` directory **next to** the
`.themex` folder:

```
my-theme.themex/          ← your project
builds/
├── vscode/               ← generated
│   ├── mydarktheme-color-theme.json
│   ├── mylighttheme-color-theme.json
│   └── package.json
├── obsidian/             ← copy the folders inside into <vault>/.obsidian/themes/
│   ├── My Theme/         ← first light and first dark theme
│   │   ├── manifest.json
│   │   └── theme.css
│   └── My Theme 2/       ← second light and second dark theme, and so on
└── plasma/               ← copy into ~/.local/share/
    ├── color-schemes/    ← one per theme
    ├── desktoptheme/     ← Plasma styles, for ~/.local/share/plasma/
    └── look-and-feel/    ← global themes, for ~/.local/share/plasma/
```

`builds/vscode/` is a valid VS Code extension folder. You can either:

- Point `--extensionDevelopmentPath` at it while developing, or
- Package it with [`vsce`](https://github.com/microsoft/vscode-vsce)
  (`cd builds/vscode && vsce package`) and install the resulting `.vsix`.

An Obsidian theme holds at most one light and one dark variant, so themes are
paired in the order they appear in `theme.yml`. A theme without a partner gets a
folder of its own. Code blocks in Obsidian take their colors from `rules`, or
from the named colors where no rule matches.

VS Code's own documentation covers the format of the generated files:

- [Color Theme](https://code.visualstudio.com/api/extension-guides/color-theme):
  how color themes are structured and packaged.
- [Theme Color](https://code.visualstudio.com/api/references/theme-color):
  every editor and window color ID. themeX currently sets only editor area
  colors (background, text, cursor, whitespace, current line and selection).
- [Syntax Highlight Guide](https://code.visualstudio.com/api/language-extensions/syntax-highlight-guide):
  the TextMate scopes matched by `scope` and `scopes`.

## Validating

```bash
themex test
```

Runs the same validation `themex` uses before generating, but without writing
anything. Useful for CI. Returns `0` on success, `1` on error.

## CLI reference

```
themex                   Build the .themex folder in the current directory.
themex <dir>.themex      Build the given folder.
themex test              Validate the project in the current directory.
themex --version         Print the version.
```

Anything else prints the help banner.

## Building from source

```bash
make           # build → dist/themex
make test      # go test ./...
make vet       # go vet ./src
make fmt       # gofmt -w ./src
make clean     # rm -rf dist
make run ARGS="test"
```

### Versions

Releases are git tags such as `v2.0.0`. `make` takes the version from the
latest tag; without git history, pass it in with `make VERSION=2.0.0`.

## Project layout

```
themeX/
├── Makefile
├── go.mod
├── README.md
├── src/
│   ├── main.go     # CLI entrypoint, banner, help
│   ├── yaml.go     # tiny YAML parser (stdlib only)
│   ├── theme.go    # data model, loader, validator
│   ├── colors.go   # hex / .named color resolution
│   ├── vscode.go   # VS Code theme + extension generator
│   ├── palette.go  # interface colors and color conversion
│   ├── obsidian.go # Obsidian theme generator
│   └── plasma.go   # Plasma color scheme, Plasma style + global theme
└── dist/           # build output (gitignored)
```

## What changed from the original

If you used themeX before, the important differences are:

- **Go instead of Node / TypeScript.** No `npm install`, no `tsc`.
- **No adaptor plugin system.** The builders are compiled in.
- **No `themex init`.** Create the folder yourself.
- **Real VS Code output.** The original shipped a `vscode.adaptorX` that was
  a stub; this one produces complete `*-color-theme.json` files plus a
  `package.json` extension manifest.
- **Same `.themex` format.** Existing `theme.yml` files work as-is.
- **Same output location.** `../builds/<editor>/`.

## License

Apache-2.0. Copyright 2016-present Kary Foundation, Inc.
