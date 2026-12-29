# Changelog

## Unreleased

### Added

- **Overlays.** `overlays/<target>.yml` holds what only one target needs: its own color keys, manifest fields, and changes to anything in `theme.yml`. Files in `overlays/<target>/` are copied into the output.
- **Schemas.** `theme.yml` can declare `schema: themex/theme/v1`, which makes unknown keys and invalid colors errors. Files without it still ignore unknown keys and give invalid colors a fallback. Overlays must declare `themex/overlay/v1`.
- **JSON schemas** for `theme.yml` and overlays in `schemas/`, for completion and errors in the editor.
- **VS Code window colors.** The side bar, status bar, tabs, lists, inputs, panel, terminal and more now follow `interface` and the named colors. `themex/vscode/v1` roles in `overlays/vscode.yml` change them in groups, and `default` leaves one to VS Code.
- A warning for color keys that VS Code does not know, grouped by prefix, and for colors that Obsidian and Plasma need but the theme does not define.
- `themex test` takes a folder, and `themex --help` prints the help.
- **Obsidian builder.** Writes themes to `builds/obsidian/`. An Obsidian theme holds one light and one dark variant at most, so themes are paired in the order they appear in `theme.yml`, and one without a partner gets its own folder. Code blocks are colored from `rules`.
- **KDE Plasma builder.** Writes a color scheme, a Plasma style and a global theme for each theme to `builds/plasma/`. The style and global theme are based on Breeze.
- `themex --version`, which also lists the targets and the app versions they are for. `make` takes the version from the latest git tag, or from `make VERSION=…`.
- Homebrew formula. Needs `--HEAD` until there is a tagged release.
- Nix package and flake, with a development shell and an `.envrc` for direnv.

### Input Schema Changes

All new fields are optional. Mistakes that used to go unnoticed can now fail the build, see [Changed](#changed).

**`theme.yml`**: each theme can have an `interface` section with colors for the window around the editor. Values are hex colors or named colors, as in `settings`.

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
        folder: ".orange"
        activeTab: ".orange"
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
| `navigation.folder` | Folder names (Obsidian) | `.orange` |
| `navigation.activeTab` | Active tab (Obsidian, VS Code) | `.orange` |

**Project metadata**: can now be written at the top level of `theme.yml` as well as in `project.yml`. This covers the existing `name`, `publisher` and `repository`, and the three new fields below. If a key is in both files, `project.yml` wins.

| Field | Used for | Default |
|-------|----------|---------|
| `title` | Name of the VS Code extension and the Obsidian theme, and in Plasma descriptions and IDs | Folder name |
| `id` | Prefix of the Plasma style and global theme IDs | `org.themex.<title>` |
| `license` | License recorded in the VS Code, Obsidian and Plasma output | Left out |

### Changed

- **More mistakes are errors**, with or without a `schema`: a `project.yml` that cannot be read, two themes with the same name, a key that is set twice, text that does not fit the indentation around it, and YAML that themeX does not support, such as `[a, b]`. Syntax errors give the line number.
- The display name of the VS Code extension is the `title`, or else the folder name. It was the `description`.
- `themex` and `themex test` find the project the same way: the given or current folder if it ends in `.themex`, or else the only `.themex` folder in it.
- Errors and warnings go to stderr. Unknown arguments, and running without a project, return `1` instead of printing the help.
- Colors that are missing from a theme without `baseColor` and `style` become white instead of black, as such a theme is dark.
- **VS Code themes look different.** They used to set only editor colors and leave the window to VS Code.
- Nothing is written unless every target builds. `themex test` also checks overlays.
- Warnings about skipped rules are printed once, not once per theme.
- The VS Code `package.json` now includes `author` and `license`. It also uses a top-level `name`, `publisher` or `repository` in `theme.yml`, which were ignored before.

### Fixed

- A comment after text with an apostrophe, as in `Kary's theme # note`, is no longer part of the text.
- `\\` in a double-quoted text is always a backslash, also before an `n` or `t`.
- A key without a value in a YAML file no longer takes the lines after it as its own.
- README: the required Go version is set to `1.23.5` instead of `1.21`.
- README: `package.json` is always written.

### Known limitations

- The Obsidian and Plasma builders need `red`, `green`, `blue`, `pink` and `orange` in `colors`, and all the editor `settings`. Missing ones become white in dark themes and black in light themes. VS Code leaves such colors at its own default instead.
- Obsidian headings, links, bold and italic use the named colors, not `rules`.
