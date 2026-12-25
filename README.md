# Panda Editor

Panda Editor is a native desktop code editor and workspace built with **Go**, **Wails 3.2.0**, and **FluidUI**. It is designed as a fast, aesthetically refined alternative to VS Code: the main UI is drawn directly on the GPU in Go, with no web frontend, while a Wails webview fallback keeps it usable on systems without GPU acceleration.

## Highlights

- GPU-rendered native UI via Wails 3.2 FluidUI
- File explorer with language-aware icons and metadata
- Dockable, tabbed code editors with syntax highlighting and line numbers
- Integrated terminal with native ConPTY support on Windows
- Command palette, quick open, find/replace, go-to-line
- Source control panel with Git status, diff, stage and commit
- Workspace search and replace
- Markdown preview for Markdown files
- Built-in Carbon & Ember / Graphite & Sage themes
- VS Code-style keyboard shortcuts
- Webview fallback when FluidUI cannot start
- CLI terminal editor preserved in `cli-panda/`
- Promotional landing site in `docs/`

## Requirements

- Go 1.27+
- Wails CLI 3.2.0
- Linux: GTK 4 and WebKitGTK 6.0 development packages
- A GPU capable of running FluidUI, or `WAILS_FLUIDUI_SOFTWARE=1` for software rendering on Windows/Linux

## Run

```sh
wails3 dev
```

Save a `.go` file and the application rebuilds and restarts.

## Build

```sh
wails3 build
```

The application is written to `bin/panda-editor.exe` on Windows.

## Package

```sh
wails3 package
```

Wails creates platform-native packages:

- Windows: `.exe` and NSIS installer
- macOS: `.app` and `.dmg`
- Linux: `.deb`, `.rpm`, Arch and AppImage packages

The release workflow additionally builds a Windows installer with Inno Setup.

## CLI Editor

The original terminal editor remains available in `cli-panda/`:

```sh
cd cli-panda
go build -o panda .
./panda --help
```

## Tests

```sh
go test ./...
cd cli-panda && go test ./...
```

## Landing Page

The promotional site lives in `docs/` and can be served locally with any static file server:

```sh
cd docs
python -m http.server 8000
```

It is also ready for GitHub Pages by selecting the `/docs` folder as the source.

## CI/CD

GitHub Actions workflows are included:

- `.github/workflows/ci.yml` — tests and builds on Ubuntu, macOS and Windows using Bun for repository checks
- `.github/workflows/release.yml` — builds and publishes cross-platform artifacts, including an Inno Setup installer on Windows

## Key Shortcuts

| Shortcut | Action |
| --- | --- |
| `Ctrl/Cmd+P` | Quick Open |
| `Ctrl/Cmd+Shift+P` or `F1` | Command Palette |
| `Ctrl/Cmd+S` | Save |
| `Ctrl/Cmd+Shift+S` | Save As |
| `Ctrl/Cmd+N` | New File |
| `Ctrl/Cmd+O` | Open File |
| `Ctrl/Cmd+W` | Close Editor |
| `Ctrl/Cmd+B` | Toggle Sidebar |
| `Ctrl/Cmd+J` / `` Ctrl/Cmd+` `` | Toggle Terminal |
| `Ctrl/Cmd+Shift+F` | Search in Files |
| `Ctrl/Cmd+H` | Find and Replace |
| `Ctrl/Cmd+G` | Go to Line |
| `Ctrl/Cmd+/` | Toggle Line Comment |
| `Ctrl/Cmd+Shift+K` | Delete Line |
| `Alt+Up/Down` | Move Line |
| `Shift+Alt+Down` | Duplicate Line |
| `Ctrl/Cmd+L` | Select Line |
| `F5` | Run Package |
| `Ctrl/Cmd+Shift+B` | Build |
| `Ctrl/Cmd+,` | Settings |

## Project Layout

```text
panda_editor/
├── main.go                 Wails 3.2 FluidUI application entry point
├── ide.go                  IDE UI, panels, dialogs and file operations
├── theme.go                Carbon & Ember / Graphite & Sage theme
├── search.go               Workspace search and replace
├── git.go                  Git status, diff, stage and commit helpers
├── build/                  Icons and platform build assets
├── cli-panda/              Migrated terminal editor and cherry framework
├── docs/                   Promotional landing page and direction brief
└── wails.yaml              Native FluidUI project configuration
```

## License

See the repository license and third-party notices for details.