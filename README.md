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
library). It targets **Visual Studio Code**, **Obsidian** and **KDE Plasma**.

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

<details>
<summary><b>With Nix</b></summary>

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

</details>

### Requirements

- Go ≥ 1.23.5 (build time only; Homebrew and Nix provide it).
- Nothing at runtime. The binary is fully static.

## Creating a theme project

A themeX project is **just a folder ending in `.themex`**:

```
my-theme.themex/
├── theme.yml      # the theme definition (required)
├── project.yml    # extension metadata   (optional)
└── overlays/      # settings for one target (optional)
```

To start one:

```bash
themex init my-theme
```

This creates `my-theme.themex/theme.yml` with a dark and a light variant, ready to build
and edit. Inside an empty `.themex` folder, run `themex init` without a name. It never
replaces an existing `theme.yml`.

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

Colors for the window around the editor. Anything left out follows the editor or the rest
of the window (see `palette` in `internal/themex/resolve.go`). Obsidian and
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

Optional. Used for the VS Code extension manifest and the Obsidian and Plasma theme
names. Put these keys at the top level of `theme.yml` or in a `project.yml` next to
it. If a key is in both, `project.yml` wins.

```yaml
name: my-theme                          # extension id (defaults to folder name)
publisher: your-publisher-id            # VS Code marketplace publisher
repository: https://github.com/you/my-theme
title: My Theme                         # display name (defaults to folder name)
id: org.example.mytheme                 # Plasma global theme id prefix
license: GPL-3.0-or-later               # included in every target's output
```

## Overlays

`theme.yml` is shared by every target. Settings for a single target go in an overlay:

```
my-theme.themex/
├── theme.yml
└── overlays/
    ├── vscode.yml        # also: obsidian.yml, plasma.yml
    └── vscode/           # copied as is into builds/vscode/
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
      activityBar.background: "252526"

rules:                             # added after the ones in theme.yml
  - name: Decorators
    scope: meta.decorator
    color: .pink
```

Only `schema` is required. An overlay can also change anything in `theme.yml`: sections
are merged by key, `themes` are matched by `name`, `rules` are added, and any other
value is replaced.

A variant's `native` wins over the shared `native`, which wins over the colors themeX
derives from the theme.

| Target | Keys in `native` | `manifest` changes |
|--------|------------------|--------------------|
| `vscode` | [Color IDs](https://code.visualstudio.com/api/references/theme-color), such as `sideBar.background` | `package.json` |
| `obsidian` | CSS variables, such as `--tag-color` | `manifest.json` |
| `plasma` | `Group/Key` in the color scheme, such as `Colors:View/DecorationFocus` | Not supported |

`id` and `label` are for VS Code only. It remembers the selected theme by `id`,
which defaults to the `uuid`, so keep it the same between releases.

Unknown color IDs only give a warning, because extensions can define their own.

### VS Code roles

Each role sets a group of VS Code's window colors. Change them in
`overlays/vscode.yml`:

```yaml
vscode:
  schema: themex/vscode/v1
  roles:                           # for every variant
    accent: .red
  themes:
    - name: My Dark Theme          # for this variant only
      roles:
        panel:
          background: "252526"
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

If the theme does not define a role's color, VS Code uses its own. To get VS Code's own
color for a single key, set it to `default` in `native`. The keys in each role are
listed in `internal/adapter/vscode/defaults.go`.

## YAML support

themeX supports nested keys, `-` lists, single-line text, quotes and comments. Other
YAML, such as `[a, b]` or `|`, is an error. So is setting a key twice.

## Schemas

`schema` is the version of the file format, not of your theme.

| File | Schema | |
|------|--------|-|
| `theme.yml` | `themex/theme/v1` | Optional |
| `overlays/<target>.yml` | `themex/overlay/v1` | Required |
| `vscode` section of `overlays/vscode.yml` | `themex/vscode/v1` | Required |

With `schema`, unknown keys and invalid colors are errors. In a `theme.yml` without it,
unknown keys are ignored and invalid colors get a fallback. New themes should set it.

### In your editor

The JSON schemas in `schemas/` give you completion and errors as you type. In VS Code,
install the
[YAML extension](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml)
and put one of these at the top of the file:

```yaml
# In theme.yml
# yaml-language-server: $schema=https://raw.githubusercontent.com/KhashayarDanesh/themeX/master/schemas/theme.v1.json

# In overlays/<target>.yml
# yaml-language-server: $schema=https://raw.githubusercontent.com/KhashayarDanesh/themeX/master/schemas/overlay.v1.json
```

Still run `themex test`: it also checks that each `.name` exists and that the target
supports the keys in its overlay.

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
themex .
```

Or point at it from anywhere:

```bash
themex path/to/my-theme.themex
```

Both do the same thing. You can also run it on the parent folder, if that has only one
`.themex` folder in it. Output goes to a `builds/` directory **next to** the `.themex`
folder:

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
folder of its own. Headings, bold, italic, links and code in Obsidian take their colors
from `rules`. Where no rule matches, links and code blocks use the named colors, and
the rest uses the text color.

See also, in the VS Code docs:

- [Color Theme](https://code.visualstudio.com/api/extension-guides/color-theme):
  theme format and packaging.
- [Theme Color](https://code.visualstudio.com/api/references/theme-color):
  color IDs for `native`.
- [Syntax Highlight Guide](https://code.visualstudio.com/api/language-extensions/syntax-highlight-guide):
  TextMate scopes for `rules`.

## Validating

```bash
themex test                          # or: themex test path/to/my-theme.themex
```

Runs the same checks `themex` does, overlays included, but without writing
anything. Useful for CI. Returns `0` on success, `1` on error.

## CLI reference

```
themex init <name>       Create a project to start from.
themex <folder>          Build the themes.
themex test [folder]     Check them, without writing.
themex --version         Print the version and the app versions it targets.
themex --help            Print the help.
```

The folder is a `.themex` folder or its parent. `themex test` defaults to the current
one, and `themex` without arguments prints the help. Errors and warnings go to stderr.
Any error returns `1`.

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

```mermaid
flowchart TD
    theme["theme.yml<br>project.yml"]
    overlay["overlays/&lt;target&gt;.yml"]
    static["overlays/&lt;target&gt;/<br>(static files)"]

    config["<b>config</b><br>parse, merge overlays,<br>check the theme"]
    themex["<b>themex</b><br>resolve .green,<br>complete the palette"]

    adapters["<b>adapter/&lt;target&gt;</b><br>vscode: roles, color IDs<br>obsidian: CSS variables<br>plasma: color groups"]

    cmd["<b>cmd/themex</b><br>add static files,<br>reject collisions,<br>print warnings, write"]
    builds["builds/&lt;target&gt;/"]

    theme --> config
    overlay --> config
    static --> config
    config -->|"colors and rules"| themex
    config -->|"metadata and<br>other overlay keys"| adapters
    themex -->|"resolved variants"| adapters
    config -->|"static files"| cmd
    adapters -->|"files and warnings"| cmd
    cmd --> builds
```

The packages are in `internal/`:

- **`config`** reads the project, merges overlays and checks the result.
- **`themex`** resolves colors and completes palettes. It does not handle metadata,
  files or targets.
- **`adapter/<target>`** turns palettes and overlay keys into the target's files. It
  does not read, write or print anything itself.
- **`encoding`** (not in the diagram) reads YAML and writes CSS, INI and JSON.

A test enforces which packages may import each other. Nothing is written unless every
target builds.

### Adding a target

Implement `adapter.Adapter` in a new package and add it to `adapters` in
`cmd/themex/main.go`. Its name is used for its `builds/` folder and its overlay.

### Updating the expected output

If you meant to change the output, run `go test ./cmd/themex -update` and review the diff
in `cmd/themex/testdata/golden`.

### Updating the VS Code color IDs

Color IDs are checked against VS Code's own list, which is in
`internal/adapter/vscode/known_colors/` and named after its VS Code version. To replace it
with the list of another version:

```bash
make VSCODE_VERSION=1.151.1
```

To keep that version, also change `VSCODE_VERSION` in the `Makefile`. `make` only needs
network access when it does not have the list yet.

<details>
<summary><b>With Nix</b></summary>

Override the package. Leave out `vscodeColorsHash` and Nix prints the right one:

```nix
themex.override {
  vscodeVersion = "1.151.1";
  vscodeColorsHash = "sha256-...";
}
```

</details>

## What changed from the original

If you used themeX before, the important differences are:

- **Go instead of Node / TypeScript.** No `npm install`, no `tsc`.
- **No adaptor plugin system.** The adapters are compiled in.
- **Real VS Code output.** The original shipped a `vscode.adaptorX` that was
  a stub; this one produces complete `*-color-theme.json` files plus a
  `package.json` extension manifest.
- **Same `.themex` format.** Existing `theme.yml` files work, but some mistakes that were
  ignored before are now errors, such as setting a key twice.
- **Same output location.** `../builds/<editor>/`.

## License

Apache-2.0. Copyright 2016-present Kary Foundation, Inc.
