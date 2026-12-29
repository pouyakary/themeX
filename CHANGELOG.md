# Changelog

## Unreleased

### Added

- **Overlays:** `overlays/<target>.yml` holds settings for one target, such as its own color keys and manifest fields, and can override anything in `theme.yml`. Files in `overlays/<target>/` are copied to the output.
- **Obsidian themes** in `builds/obsidian/`. Each holds at most one light and one dark variant, paired in the order they appear in `theme.yml`. Headings, bold, italic, links and code take their colors from `rules`.
- **KDE Plasma themes** in `builds/plasma/`: a color scheme, a Plasma style and a global theme for each variant, based on Breeze.
- **VS Code window colors:** the side bar, status bar, tabs, lists, inputs, panel and terminal follow `interface` and the named colors. Roles in `overlays/vscode.yml` change them in groups, and `default` leaves a color to VS Code.
- **Strict mode:** `schema: themex/theme/v1` in `theme.yml` turns unknown keys and invalid colors into errors. Overlays must declare `themex/overlay/v1`.
- **JSON schemas** in `schemas/`, for completion and checks in editors.
- **Warnings** for color keys that VS Code does not know, and for missing colors that Obsidian and Plasma need.
- `themex init <name>` creates a project with a dark and a light variant.
- `themex test` takes a folder, and also checks overlays.
- `themex --help`, and `themex --version`, which lists the targets and the app versions they support.
- `make` takes the version from the latest git tag, or from `make VERSION=…`.
- Homebrew formula. It needs `--HEAD` until there is a tagged release.
- Nix package and flake, with a development shell and an `.envrc` for direnv.

### Input Schema Changes

All new fields are optional.

**`interface`**, in each theme, sets the colors of the window around the editor. Values are hex or named colors, as in `settings`.

```yaml
themes:
  - name: My Dark Theme
    # colors, settings, ...
    interface:
      window:
        background: "#181818"
        raised: "#222222"
        border: "#333333"
        text: "#cccccc"
        mutedText: ".comment"
      highlight:
        background: "#264f78"
        text: "#ffffff"
      statusBar:
        background: "#181818"
        text: "#cccccc"
      navigation:
        folder: ".blue"
        activeTab: ".blue"
```

| Field | Used for | Default |
|-------|----------|---------|
| `window.background` | Sidebars, windows and title bars | `settings.background` |
| `window.raised` | Buttons and alternate backgrounds | `window.background` |
| `window.border` | Borders (Obsidian, VS Code) | `settings.invisibles` |
| `window.text` | Window text | `settings.foreground` |
| `window.mutedText` | Inactive text | `settings.comment` |
| `highlight.background` | Hovered and selected files (Obsidian, VS Code) | `settings.selection` |
| `highlight.text` | Hovered and selected files, ribbon icons (Obsidian, VS Code) | `settings.foreground` |
| `statusBar.background` | Status bar (Obsidian, VS Code) | `window.background` |
| `statusBar.text` | Status bar (Obsidian, VS Code) | `settings.foreground` |
| `navigation.folder` | Folder names (Obsidian) | `window.text` |
| `navigation.activeTab` | Active tab (Obsidian, VS Code) | `settings.foreground` |

**Project metadata** can go at the top level of `theme.yml` as well as in `project.yml`, which wins if both set a key. That covers `name`, `publisher`, `repository` and three new fields:

| Field | Used for | Default |
|-------|----------|---------|
| `title` | Name of the VS Code extension and the Obsidian theme, and in Plasma descriptions and IDs | Folder name |
| `id` | Prefix of the Plasma style and global theme IDs | `org.themex.<title>` |
| `license` | License recorded in the VS Code, Obsidian and Plasma output | Left out |

### Changed

- **VS Code themes look different**, as they now set window colors and not just editor colors.
- **`themex` without arguments always prints the help.** Use `themex .` to build the current folder. `themex test` still defaults to it.
- **More mistakes are errors**, with or without a `schema`: an unreadable `project.yml`, duplicate theme names or keys, inconsistent indentation, and unsupported YAML such as `[a, b]`. Syntax errors give the line number.
- The VS Code display name is the `title`, or the folder name without one. It was the `description`.
- The VS Code `package.json` includes `author` and `license`, and uses `name`, `publisher` and `repository` from `theme.yml`.
- `themex` and `themex test` both accept a `.themex` folder, or a folder with exactly one in it.
- Errors and warnings go to stderr. Unknown arguments, and folders without a project, return `1` instead of printing the help.
- Nothing is written unless every target builds.
- Missing colors in a theme without `baseColor` and `style` become white instead of black, as such a theme is dark.
- Warnings about skipped rules are printed once, not once per theme.

### Fixed

- A comment after text with an apostrophe, as in `Kary's theme # note`, is no longer part of the text.
- `\\` in double-quoted text is always a backslash, also before an `n` or `t`.
- A key without a value no longer takes the lines after it as its own.
- The README gives the right Go version, `1.23.5`, and says that `package.json` is always written.

### Internal changes

`src/` is split into packages:

- `cmd/themex`: the command line, and writing the output
- `internal/config`: reads the project, merges overlays and checks the result
- `internal/themex`: resolves colors and fills in missing ones
- `internal/adapter/<target>`: turns the colors into files for VS Code, Obsidian or Plasma
- `internal/encoding`: reads YAML, and writes CSS, INI and JSON

Only the adapters know about a specific app. Each gets the resolved colors, the metadata and its own overlay keys, and returns files for `cmd/themex` to write. Adapters cannot import each other, and a test checks that.

A new target is one package and a line in `cmd/themex/main.go`. Adapters are compiled in, not loaded as plugins.

### Known limitations

- Obsidian and Plasma need `red`, `green`, `blue`, `pink` and `orange` in `colors`, and all the editor `settings`. Missing ones become white in dark themes and black in light ones. VS Code uses its own defaults instead.
