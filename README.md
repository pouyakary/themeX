<img src="https://cloud.githubusercontent.com/assets/2157285/17261214/d2ee31f4-55e9-11e6-9e8e-4980ffe43c68.png" width="100" />

**The Universal Color Scheme Generator**

## What is this?

When you're writing a color scheme you end up having some concerns:

- There are many editors to support.
- You have to develop both for **Light** and **Dark**. The only difference between
  light and dark is the tone of the colors — why not define both in one place
  and let the software generate the rest?

themeX solves both. You define a theme **once**, alongside both its
**dark** and **light** variants, and themeX compiles it into the format your
editor actually wants.

This is the **second-generation** implementation. The original was a Node /
TypeScript project. This one is a **single static Go binary** with **zero
runtime dependencies** and **zero build dependencies** (just the Go standard
library). It targets **Visual Studio Code**, **Obsidian** and **KDE Plasma**;
targets are adapters compiled into the binary, not plugins.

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

A themeX project is **just a folder ending in `.themex`**:

```
my-theme.themex/
├── theme.yml      # the theme definition (required)
├── project.yml    # extension metadata   (optional)
└── overlays/      # what only one target needs (optional)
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
schema: themex/theme/v1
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
| `schema` | string (optional) | Format of this file, see [Schemas](#schemas). |
| `version` | string | Theme version. |
| `author` | string | Author name. |
| `description` | string | Theme description. |
| `colorSpaceName` | string (optional) | Accepted for existing themes, but not used. |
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

Colors for the window around the editor. Anything left out falls back to an editor
setting or a named color (see `palette` in `internal/themex/resolve.go`). Obsidian and
Plasma also expect `red`, `green`, `blue`, `pink` and `orange` in `colors`.

| Category | Keys | Used for |
|----------|------|----------|
| `window` | `background`, `raised`, `border`, `text`, `mutedText` | Sidebars, windows, toolbars and titles. |
| `highlight` | `background`, `text` | Hovered and selected files, ribbon icons (Obsidian, VS Code). |
| `statusBar` | `background`, `text` | Status bar (Obsidian, VS Code). |
| `navigation` | `folder`, `activeTab` | Folder names (Obsidian) and the active tab (Obsidian, VS Code). |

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

## Project metadata

Optional. Supplies the metadata wrapped around your theme: the VS Code
**extension** manifest, and the names used by Obsidian and Plasma. Write these
keys at the top level of `theme.yml`, or in a `project.yml` next to it. If a key
is in both, `project.yml` wins.

```yaml
name: my-theme                          # extension id (defaults to folder name)
publisher: your-publisher-id            # VS Code marketplace publisher
repository: https://github.com/you/my-theme
title: My Theme                         # display name (defaults to folder name)
id: org.example.mytheme                 # Plasma global theme id prefix
license: GPL-3.0-or-later               # recorded in the output of every builder
```

Skip them entirely if the defaults are fine.

## Overlays

`theme.yml` holds what every target shares. What only one target needs goes in an
overlay, next to it:

```
my-theme.themex/
├── theme.yml
└── overlays/
    ├── vscode.yml        # also: obsidian.yml, plasma.yml
    └── vscode/           # files copied into builds/vscode/ as they are
        └── icon.png
```

```yaml
# overlays/vscode.yml
schema: themex/overlay/v1

manifest:                          # merged into package.json
  displayName: My Theme
  icon: icon.png

native:                            # the target's own keys, for every variant
  editorError.foreground: .red

themes:
  - name: My Dark Theme            # a name from theme.yml
    label: My Theme (Dark)
    settings:                      # or any other key from theme.yml
      caret: .red
    native:                        # for this variant only
      activityBar.background: "171717"

rules:                             # added after the ones in theme.yml
  - name: Decorators
    scope: meta.decorator
    color: .pink
```

Every field but `schema` is optional. Besides the target's own keys, an overlay can
change anything in `theme.yml`: sections are merged by key, `themes` are matched by
`name`, `rules` are added, and any other value is replaced.

The most specific value wins: `native` of a variant, then the shared `native`, then
what themeX derives from the theme.

| Target | Keys in `native` | `manifest` changes |
|--------|------------------|--------------------|
| `vscode` | [Color IDs](https://code.visualstudio.com/api/references/theme-color), such as `sideBar.background` | `package.json` |
| `obsidian` | CSS variables, such as `--tag-color` | `manifest.json` |
| `plasma` | `Group/Key` in the color scheme, such as `Colors:View/DecorationFocus` | Not supported |

`id` and `label` are for VS Code only. It remembers the selected theme by `id`,
which defaults to the `uuid`, so keep it the same between releases.

Color IDs that VS Code does not know give a warning, not an error, as extensions
have their own.

### VS Code roles

themeX derives VS Code's window colors from `interface` and the named colors. To
change a group of them at once, set its role in `overlays/vscode.yml`:

```yaml
vscode:
  schema: themex/vscode/v1
  roles:                           # for every variant
    accent: .green
  themes:
    - name: My Dark Theme          # for this variant only
      roles:
        panel:
          background: "1C211C"
```

| Role | Used for | Default |
|------|----------|---------|
| `accent` | Focus, links, progress and the active activity bar item | `.blue` |
| `error`, `warning`, `info`, `success` | Problems, and deleted, modified and added lines | `.red`, `.orange`, `.blue`, `.green` |
| `sidebar.background`, `.header`, `.text`, `.mutedText`, `.border` | Side bar, activity bar, title bar and inactive tabs | `interface.window` |
| `widget.background`, `.text`, `.border` | Inputs, dropdowns, menus and editor widgets | `interface.window` |
| `statusBar.background`, `.text` | Status bar | `interface.statusBar` |
| `listActive.background`, `.text` | Hovered and selected list items | `interface.highlight` |
| `tabActive.background`, `.text` | Active tab | `settings.background`, `interface.navigation.activeTab` |
| `button.background`, `.text` | Buttons and badges | `.blue`, `settings.background` |
| `panel.background`, `.text` | Panel and terminal | `settings.background`, `settings.foreground` |

A role whose color the theme does not define is left to VS Code. To leave a single
color to VS Code, set it to `default` in `native`. The keys behind each role are in
`internal/adapter/vscode/defaults.go`.

## YAML support

themeX reads the part of YAML shown in this document: nested keys, `-` lists, text on
one line, quotes and comments. Anything else, such as `[a, b]` or `|`, is an error, and
so is setting a key twice.

## Schemas

`schema` states which version of a file's format it is written for. It is separate
from the `version` of your theme.

| File | Schema | |
|------|--------|-|
| `theme.yml` | `themex/theme/v1` | Optional |
| `overlays/<target>.yml` | `themex/overlay/v1` | Required |
| `vscode` section of `overlays/vscode.yml` | `themex/vscode/v1` | Required |

With `schema`, unknown keys and invalid colors are errors. A `theme.yml` without it
is read leniently: unknown keys are ignored and invalid colors get a fallback. New themes should declare it.

### In your editor

`schemas/` has JSON schemas for completion, descriptions and errors while you type. In
VS Code, install the
[YAML extension](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml)
and put one of these at the top of the file:

```yaml
# In theme.yml
# yaml-language-server: $schema=https://raw.githubusercontent.com/KhashayarDanesh/themeX/master/schemas/theme.v1.json

# In overlays/<target>.yml
# yaml-language-server: $schema=https://raw.githubusercontent.com/KhashayarDanesh/themeX/master/schemas/overlay.v1.json
```

They do not replace `themex test`, which also checks that each `.name` exists and that the
target supports the keys in its overlay.

## Colors

A color value in a `rule` or in `settings` can be:

- **A hex color:** `"#61AFEF"`, `"61afef"`, `"#61AFEFFF"`. The leading `#`
  is optional; case is normalized to uppercase in the output.
- **A named reference:** `".blue"` — resolved against `themes[].colors.blue`
  **for that specific variant**. This is how one rule produces a different
  color in the dark and light theme.

If the value can't be resolved (bad hex, unknown name), a file with a
`schema` fails to build. In a `theme.yml` without one, themeX falls back to
`#FFFFFF` on a dark theme and `#000000` on a light theme. Obsidian and Plasma need
every color, so they do the same for missing ones, with a warning.

## Building

From **inside** the `.themex` folder:

```bash
themex
```

Or point at it from anywhere:

```bash
themex path/to/my-theme.themex
```

Both do the same thing. A folder that holds a single `.themex` folder works too,
so you can also run `themex` from the parent folder. Output goes to a `builds/` directory **next to** the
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
  every editor and window color ID, for `native` in an overlay.
- [Syntax Highlight Guide](https://code.visualstudio.com/api/language-extensions/syntax-highlight-guide):
  the TextMate scopes matched by `scope` and `scopes`.

## Validating

```bash
themex test                          # or: themex test path/to/my-theme.themex
```

Runs the same checks `themex` does, overlays included, but without writing
anything. Useful for CI. Returns `0` on success, `1` on error.

## CLI reference

```
themex [folder]          Build the themes.
themex test [folder]     Check them, without writing.
themex --version         Print the version, and which versions of apps the adapters target for.
themex --help            Print the help.
```

The folder ends in `.themex`, or has one such folder in it. It defaults to the current
one. Errors and warnings go to stderr, and any error returns `1`.

## Building from source

```bash
make           # build → dist/themex
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt -w cmd internal
make clean     # rm -rf dist
make run ARGS="test"
```

### Versions

Releases are git tags such as `v2.0.0`. `make` takes the version from the
latest tag; without git history, pass it in with `make VERSION=2.0.0`.

## Architecture

```
 my-theme.themex/
┌───────────────────────┐  ┌────────────────────────┐  ┌──────────────────────┐
│ theme.yml             │  │ overlays/<target>.yml  │  │ overlays/<target>/   │
│ project.yml           │  │                        │  │ static files         │
└───────────┬───────────┘  └───────────┬────────────┘  └──────────┬───────────┘
            ▼                          ▼                          ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ config       parse, merge trees, check theme, read static files             │
└───────────┬──────────────────────────┬──────────────────────────┬───────────┘
            │ colors and rules,        │ metadata, and            │ static
            │ typed and merged         │ all other overlay keys,  │ files
            ▼                          │ untyped                  │
┌───────────────────────┐              │                          │
│ themex                │              │                          │
│ resolve .green        │              │                          │
│ complete the palette  │              │                          │
└───────────┬───────────┘              │                          │
            │ themex.Variant           │ adapter.Metadata         │
            │                          │ adapter.Overlay          │
            └────────────┬─────────────┘                          │
                         │ adapter.Theme                          │
═══ generic above, target-specific below ═════════════════════════╪════════════
                         │                                        │
        ┌────────────────┼────────────────┐                       │
        ▼                ▼                ▼                       │
┌───────────────┐ ┌──────────────┐ ┌──────────────┐               │
│ vscode        │ │ obsidian     │ │ plasma       │               │
│ roles,        │ │ CSS          │ │ color groups │               │
│ color IDs     │ │ variables    │ │              │               │
└───────┬───────┘ └──────┬───────┘ └──────┬───────┘               │
        └────────────────┼────────────────┘                       │
                         ▼ files and warnings                     ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│ cmd/themex   adds static files, rejects collisions, prints warnings, writes │
└───────┬────────────────────────┬────────────────────────┬───────────────────┘
        ▼                        ▼                        ▼
 builds/vscode/           builds/obsidian/         builds/plasma/
```

- **`config`** reads the project, merges a target's overlay into the theme and checks
  the result.
- **`themex`** resolves colors and completes palettes. It knows nothing about
  metadata, files or targets.
- **`adapter/<target>`** maps palettes to the target's own keys, and decides what the
  untyped overlay keys mean. Adapters do not read, write or print.
- **`encoding`**, not shown, reads YAML and writes CSS, INI and JSON.

These are in `internal/`. A test checks which of them may import each other. Nothing
is written unless every target builds.

To add a target, implement `adapter.Adapter` in a package of its own and add it to
`adapters` in `cmd/themex/main.go`. Its name becomes its folder in `builds/` and the
name of its overlay.

After an intended change in output, run `go test ./cmd/themex -update` and review the
difference in `cmd/themex/testdata/golden`. To check color IDs against a newer VS Code,
change the version in the `go:generate` line of `internal/adapter/vscode/vscode.go` and run
`go generate ./...`.

To check against another VS Code in a single build, pass its version in. This needs the
network, and `make` rewrites `known_colors.go`:

```sh
make VSCODE_VERSION=1.151.1
```

With Nix, override the package. Nix prints the right hash if you leave `vscodeColorsHash`
out:

```nix
themex.override {
  vscodeVersion = "1.151.1";
  vscodeColorsHash = "sha256-...";
}
```

## What changed from the original

If you used themeX before, the important differences are:

- **Go instead of Node / TypeScript.** No `npm install`, no `tsc`.
- **No adaptor plugin system.** The adapters are compiled in.
- **No `themex init`.** Create the folder yourself.
- **Real VS Code output.** The original shipped a `vscode.adaptorX` that was
  a stub; this one produces complete `*-color-theme.json` files plus a
  `package.json` extension manifest.
- **Same `.themex` format.** Existing `theme.yml` files work, unless they contain a
  mistake that went unnoticed before, such as a key that is set twice.
- **Same output location.** `../builds/<editor>/`.

## License

Apache-2.0. Copyright 2016-present Kary Foundation, Inc.
