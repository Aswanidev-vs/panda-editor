package main

import (
	_ "embed"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

//go:embed Logo.png
var logoBytes []byte

const (
	explorerID      = "explorer"
	workspaceHostID = "workspace-host"
)

var (
	procStdin  io.WriteCloser
	termProc   *exec.Cmd
	termClose  func()
	termResize func(int, int) error
	appHandle  *application.App
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		if st, err := os.Stat(os.Args[1]); err == nil && st.IsDir() {
			root = os.Args[1]
		}
	}
	_ = os.Chdir(root)
	ideRoot, _ = os.Getwd()

	fam := pandaFamily()

	app := application.New(application.Options{
		Name: "Panda Editor",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() {
			if termClose != nil {
				termClose()
				termClose = nil
			}
			if procStdin != nil {
				_ = procStdin.Close()
				procStdin = nil
			}
			if termProc != nil && termProc.Process != nil {
				_ = termProc.Process.Kill()
			}
		},
	})
	appHandle = app

	postUI := func(fn func()) {
		if ideUI != nil {
			ideUI.Post(fn)
		}
	}
	bind := func(accel string, fn func()) {
		app.KeyBinding.Add(accel, func(application.Window) { postUI(fn) })
	}
	bind("CmdOrCtrl+P", func() { quickOpenVisible.Set(true) })
	bind("CmdOrCtrl+Shift+P", func() { paletteVisible.Set(true) })
	bind("F1", func() { paletteVisible.Set(true) })
	bind("CmdOrCtrl+S", func() { saveActive() })
	bind("CmdOrCtrl+Shift+S", func() { openSaveAsDialog() })
	bind("CmdOrCtrl+N", func() { openNewFileDialog() })
	bind("CmdOrCtrl+O", func() { openFileDialog() })
	bind("CmdOrCtrl+W", func() { closeActive() })
	bind("CmdOrCtrl+Tab", func() { switchTab(1) })
	bind("CmdOrCtrl+Shift+Tab", func() { switchTab(-1) })
	bind("Ctrl+PageDown", func() { switchTab(1) })
	bind("Ctrl+PageUp", func() { switchTab(-1) })
	bind("CmdOrCtrl+B", func() { sidebarVisible.Set(!sidebarVisible.Get()) })
	bind("CmdOrCtrl+J", toggleTerminalPanel)
	bind("CmdOrCtrl+`", toggleTerminalPanel)
	bind("CmdOrCtrl+Shift+E", func() { showSidebarView("explorer") })
	bind("CmdOrCtrl+Shift+F", func() { showSidebarView("search") })
	bind("CmdOrCtrl+Shift+G", func() { showSidebarView("git"); refreshGit() })
	bind("CmdOrCtrl+Shift+D", func() { showSidebarView("run") })
	bind("CmdOrCtrl+Shift+X", func() { showSidebarView("extensions") })
	bind("CmdOrCtrl+F", func() { findVisible.Set(true) })
	bind("CmdOrCtrl+H", func() { findVisible.Set(true) })
	bind("CmdOrCtrl+G", func() { openGotoDialog() })
	bind("CmdOrCtrl+,", func() { settingsVisible.Set(true) })
	bind("F5", func() { bottomVisible.Set(true); setBottomTab("terminal"); runInTerminal("go run .") })
	bind("CmdOrCtrl+Shift+B", func() { bottomVisible.Set(true); setBottomTab("terminal"); runInTerminal("go build ./...") })
	bind("CmdOrCtrl+/", func() { toggleComment() })
	bind("CmdOrCtrl+Shift+K", func() { deleteCurrentLine() })
	bind("Alt+Up", func() { moveLine(-1) })
	bind("Alt+Down", func() { moveLine(1) })
	bind("Shift+Alt+Down", func() { duplicateLine() })
	bind("CmdOrCtrl+L", func() { selectCurrentLine() })

	autoSidebarHidden := false
	fluidWindow := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:          "Panda Editor",
		Width:          800,
		Height:         600,
		MinWidth:       560,
		MinHeight:      380,
		BackgroundType: application.BackgroundTypeTranslucent,
		Windows:        application.WindowsWindow{BackdropType: application.Mica},
		Mac:            application.MacWindow{Backdrop: application.MacBackdropTranslucent, TitleBar: application.MacTitleBarHiddenInset},
		Content: window.Content(buildIDE,
			window.WithView(func(v *window.View) {
				ideUI = v.UI
				v.Theme = fam.Dark
				v.Layout = func(width, height int) error {
					if ideUI == nil || width <= 0 {
						return nil
					}
					narrow := width < 720
					if w, ok := ideUI.Lookup("top-menus"); ok {
						w.Hidden = narrow
					}
					if w, ok := ideUI.Lookup("top-search-hint"); ok {
						w.Hidden = width < 720
					}
					if narrow && sidebarVisible.Get() {
						sidebarVisible.Set(false)
						autoSidebarHidden = true
					} else if !narrow && autoSidebarHidden {
						sidebarVisible.Set(true)
						autoSidebarHidden = false
					}
					return nil
				}
				v.OnSystemPreferences = func(fluidui.SystemPreferences) { v.Theme = fam.Dark }
				ideApplyTheme = func(light, dark fluidui.Theme) {
					if dark.Dark {
						v.ShowTheme(dark)
					} else {
						v.ShowTheme(light)
					}
				}
				v.UI.Post(func() {
					if ideWorkspace != nil {
						if err := ideWorkspace.Mount(ideUI, fluidui.WorkspaceProps{
							ID:     "workspace",
							Parent: workspaceHostID,
							Flex:   fluidui.FlexStyle{Grow: 1, MinHeight: fluidui.Px(0)},
						}); err != nil {
							log.Printf("workspace mount: %v", err)
						}
					}
					if termCtl != nil && ideUI.Viewport.W > 0 {
						cols := int((ideUI.Viewport.W - 22) / fluidui.TerminalCellWidth(13))
						if cols > 20 {
							_ = termCtl.Resize(cols, 8)
						}
					}
					if _, err := os.Stat("main.go"); err == nil {
						openFile("main.go")
					}
					refreshGit()
					highlightActivity("explorer")
					startTerminal()
				})
			}),
			window.Theme(fam),
		),
	})

	if fluidWindow == nil {
		runWebviewFallback(app)
		return
	}
	if err := app.Run(); err != nil {
		log.Printf("FluidUI failed to start: %v — falling back to webview", err)
		runWebviewFallback(app)
	}
}

func fileIconInfo(name string, isDir bool) (iconName string, detail string, muted bool) {
	if isDir {
		return "folder", "", false
	}
	lower := strings.ToLower(name)
	switch lower {
	case "go.mod":
		return "package", "MOD", false
	case "go.sum":
		return "lock", "SUM", true
	case "dockerfile":
		return "box", "DOCKER", false
	case "makefile":
		return "hammer", "MAKE", false
	case "license", "license.md", "license.txt":
		return "scale", "", true
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".go":
		return "file-code", "GO", false
	case ".rs":
		return "file-code", "RS", false
	case ".js", ".mjs", ".cjs":
		return "file-code", "JS", false
	case ".jsx":
		return "file-code", "JSX", false
	case ".ts":
		return "file-code", "TS", false
	case ".tsx":
		return "file-code", "TSX", false
	case ".py":
		return "file-code", "PY", false
	case ".c", ".h":
		return "file-code", "C", false
	case ".cpp", ".cc", ".hpp":
		return "file-code", "C++", false
	case ".java":
		return "file-code", "JAVA", false
	case ".html", ".htm":
		return "globe", "HTML", false
	case ".css", ".scss", ".sass":
		return "palette", "CSS", false
	case ".sh", ".bash", ".zsh", ".ps1", ".bat", ".cmd":
		return "terminal", strings.TrimPrefix(strings.ToUpper(ext), "."), false
	case ".json", ".jsonc":
		return "braces", "JSON", false
	case ".yaml", ".yml":
		return "sliders-horizontal", "YAML", false
	case ".toml", ".ini", ".cfg":
		return "sliders-horizontal", strings.TrimPrefix(strings.ToUpper(ext), "."), false
	case ".md", ".mdx":
		return "book-open", "MD", false
	case ".txt", ".log":
		return "file-text", strings.TrimPrefix(strings.ToUpper(ext), "."), false
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
		return "image", "", false
	case ".exe", ".dll", ".bin", ".so", ".dylib":
		return "cpu", strings.TrimPrefix(strings.ToUpper(ext), "."), true
	case ".zip", ".tar", ".gz", ".7z":
		return "archive", "", true
	default:
		return "file", "", false
	}
}

func buildFileNodes(root string) []fluidui.TreeNode {
	var nodes []fluidui.TreeNode
	abs, _ := filepath.Abs(root)
	nodes = append(nodes, fluidui.TreeNode{
		ID:     abs,
		Text:   filepath.Base(abs),
		Branch: true,
		Icon:   icon("folder-open"),
	})
	skipDirs := map[string]bool{"node_modules": true, ".git": true, "bin": true, "vendor": true, ".wails": true}
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if depth > 5 {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].IsDir() != entries[j].IsDir() {
				return entries[i].IsDir()
			}
			return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
		})
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			if e.IsDir() && skipDirs[e.Name()] {
				continue
			}
			path := filepath.Join(dir, e.Name())
			iconName, detail, muted := fileIconInfo(e.Name(), e.IsDir())
			nodes = append(nodes, fluidui.TreeNode{
				ID:     path,
				Parent: dir,
				Text:   e.Name(),
				Branch: e.IsDir(),
				Icon:   icon(iconName),
				Detail: detail,
				Muted:  muted,
			})
			if e.IsDir() {
				walk(path, depth+1)
			}
		}
	}
	walk(abs, 0)
	return nodes
}

func startTerminal() {
	if termCtl == nil || ideUI == nil {
		return
	}
	if termProc != nil && termProc.Process != nil {
		return
	}
	if procStdin != nil && termClose != nil {
		return
	}

	cols, rows := 100, 12
	if ideUI.Viewport.W > 0 {
		if c := int((ideUI.Viewport.W - 22) / fluidui.TerminalCellWidth(13)); c > 20 {
			cols = c
		}
	}

	// Prefer native Windows ConPTY for real interactive shell support
	// (arrow-key history, tab completion, Ctrl+C, TUIs, colors).
	if stdin, stdout, stderr, resizeFn, closeFn, waitFn, err := startNativeTerminal(ideRoot, cols, rows); err == nil {
		procStdin = stdin
		termResize = resizeFn
		termClose = closeFn
		_ = termCtl.Resize(cols, rows)
		_, _ = termCtl.Write([]byte("\x1b[38;2;143;208;138mPanda Terminal\x1b[0m — native ConPTY\r\n"))
		go func() {
			buf := make([]byte, 4096)
			for {
				n, rerr := stdout.Read(buf)
				if n > 0 {
					data := append([]byte(nil), buf[:n]...)
					ideUI.Post(func() { _, _ = termCtl.Write(data) })
				}
				if rerr != nil {
					return
				}
			}
		}()
		if stderr != nil {
			go func() {
				buf := make([]byte, 4096)
				for {
					n, rerr := stderr.Read(buf)
					if n > 0 {
						data := append([]byte(nil), buf[:n]...)
						ideUI.Post(func() { _, _ = termCtl.Write(data) })
					}
					if rerr != nil {
						return
					}
				}
			}()
		}
		go func() {
			_ = waitFn()
			if ideUI != nil {
				ideUI.Post(func() {
					if termClose != nil {
						termClose = nil
					}
					procStdin = nil
					termResize = nil
					setStatus("Terminal session ended")
				})
			}
		}()
		return
	}

	// Fallback: piped shell process (with hidden console window on Windows).
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		shell := os.Getenv("ComSpec")
		if shell == "" {
			shell = os.Getenv("COMSPEC")
		}
		if shell == "" {
			windir := os.Getenv("WINDIR")
			if windir == "" {
				windir = `C:\Windows`
			}
			shell = filepath.Join(windir, "System32", "cmd.exe")
		}
		cmd = exec.Command(shell, "/Q", "/K")
		configureTerminalProcess(cmd)
	} else {
		cmd = exec.Command("/bin/sh", "-i")
	}
	cmd.Dir = ideRoot
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		setStatus("Terminal failed to start: " + err.Error())
		return
	}
	termProc = cmd
	procStdin = stdin
	_, _ = termCtl.Write([]byte("\x1b[38;2;143;208;138mPanda Terminal\x1b[0m — integrated shell\r\n"))
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				data := append([]byte(nil), buf[:n]...)
				ideUI.Post(func() { _, _ = termCtl.Write(data) })
			}
			if err != nil {
				if ideUI != nil {
					ideUI.Post(func() { setStatus("Terminal session ended") })
				}
				return
			}
		}
	}()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stderr.Read(buf)
			if n > 0 {
				data := append([]byte(nil), buf[:n]...)
				ideUI.Post(func() { _, _ = termCtl.Write(data) })
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		_ = cmd.Wait()
		if ideUI != nil {
			ideUI.Post(func() {
				if termProc == cmd {
					termProc = nil
					procStdin = nil
					setStatus("Terminal session ended")
				}
			})
		}
	}()
}

func runWebviewFallback(app *application.App) {
	html := `<!doctype html><html><head><title>Panda Editor (Webview Fallback)</title>
<style>html,body{margin:0;height:100%;background:#0e1015;color:#e7e2d7;font-family:system-ui}
header{padding:12px 16px;border-bottom:1px solid #262c38;display:flex;gap:12px;align-items:center}
main{display:flex;height:calc(100% - 49px)}
textarea{flex:1;margin:12px;border:1px solid #262c38;border-radius:6px;padding:12px;background:#14171e;color:#e7e2d7;font-family:ui-monospace,Consolas,monospace;font-size:14px;box-sizing:border-box;resize:none}
.badge{background:#e8a33d;color:#1c1405;border-radius:4px;padding:2px 8px;font-weight:700}
p{color:#8d877b;margin:0}</style></head>
<body><header><span class="badge">PANDA</span><strong>Panda Editor</strong><p>No GPU detected — webview fallback mode</p></header>
<main><textarea placeholder="Panda Editor webview fallback. Use cli-panda for the terminal editor, or set WAILS_FLUIDUI_SOFTWARE=1 to run FluidUI with software rendering."></textarea></main></body></html>`
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Panda Editor (Webview Fallback)", Width: 800, Height: 600,
		HTML: html,
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
