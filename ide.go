package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// ---------- shared UI state ----------

type openDoc struct {
	path      string
	title     string
	panelID   string
	editorID  string
	prop      *fluidui.Property[string]
	savedText string
	dirty     bool
	// FluidUI currently paints literal tab runes as a narrow box. Keep the
	// editor readable with expanded leading indentation, then restore tabs on
	// disk for files that use tab indentation.
	expandTabs bool
}

var (
	ideUI         *fluidui.UI
	ideWorkspace  *fluidui.Workspace
	ideToaster    *fluidui.Toaster
	explorerTree  *fluidui.TreeView
	logoBitmap    *fluidui.Bitmap
	termCtl       *fluidui.Terminal
	ideApplyTheme func(fluidui.Theme, fluidui.Theme)

	ideRoot      = "."
	ideDocs      = map[string]*openDoc{}
	ideDocOrder  []string
	ideDocSeq    int
	ideActiveDoc = ""

	activeView     = fluidui.NewProperty("explorer")
	bottomTab      = fluidui.NewProperty("terminal")
	sidebarVisible = fluidui.NewProperty(true)
	// Keep the first frame focused on the document. The terminal remains one
	// shortcut away, but an empty panel should not compete with the editor.
	bottomVisible   = fluidui.NewProperty(false)
	statusMessage   = fluidui.NewProperty("Ready")
	cursorReadout   = fluidui.NewProperty("Ln 1, Col 1")
	languageReadout = fluidui.NewProperty("Plain Text")
	searchQuery     = fluidui.NewProperty("")
	searchCase      = fluidui.NewProperty(false)
	searchRegex     = fluidui.NewProperty(false)
	searchWord      = fluidui.NewProperty(false)
	searchResults   = fluidui.NewProperty([]SearchMatch{})
	gitBranch       = fluidui.NewProperty("main")
	gitFiles        = fluidui.NewProperty([]GitFileStatus{})
	gitRepoOK       = fluidui.NewProperty(false)
	commitMessage   = fluidui.NewProperty("")
	fontSize        = fluidui.NewProperty(14.0)

	quickOpenVisible = fluidui.NewProperty(false)
	paletteVisible   = fluidui.NewProperty(false)
	settingsVisible  = fluidui.NewProperty(false)
	newFileVisible   = fluidui.NewProperty(false)
	newFolderVisible = fluidui.NewProperty(false)
	saveAsVisible    = fluidui.NewProperty(false)
	renameVisible    = fluidui.NewProperty(false)
	deleteVisible    = fluidui.NewProperty(false)
	aboutVisible     = fluidui.NewProperty(false)
	findVisible      = fluidui.NewProperty(false)
	gotoVisible      = fluidui.NewProperty(false)

	gotoLine      = fluidui.NewProperty("")
	newFileName   = fluidui.NewProperty("")
	newFolderName = fluidui.NewProperty("")
	saveAsPath    = fluidui.NewProperty("")
	renamePath    = fluidui.NewProperty("")
	findQuery     = fluidui.NewProperty("")
	replaceQuery  = fluidui.NewProperty("")

	markdownViews  = map[string]*fluidui.MarkdownView{}
	markdownPanels = map[string]string{}

	activityButtons = map[string]string{
		"explorer":   "activity-explorer",
		"search":     "activity-search",
		"git":        "activity-git",
		"run":        "activity-run",
		"extensions": "activity-extensions",
	}
)

func icon(name string) lucide.Icon {
	if ic, ok := lucide.Lookup(name); ok {
		return ic
	}
	return lucide.Circle
}

func firstDockGroup(node *fluidui.DockNode) string {
	if node == nil {
		return ""
	}
	if len(node.Tabs) > 0 {
		return node.ID
	}
	if id := firstDockGroup(node.First); id != "" {
		return id
	}
	return firstDockGroup(node.Second)
}

func groupForPanel(node *fluidui.DockNode, panel string) string {
	if node == nil {
		return ""
	}
	if len(node.Tabs) > 0 {
		for _, p := range node.Tabs {
			if p == panel {
				return node.ID
			}
		}
		return ""
	}
	if id := groupForPanel(node.First, panel); id != "" {
		return id
	}
	return groupForPanel(node.Second, panel)
}

func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".mdx", ".markdown":
		return true
	}
	return false
}

func closeMarkdownPreview(path string) {
	if id := markdownPanels[path]; id != "" && ideWorkspace != nil {
		_ = ideWorkspace.Close(id)
	}
	delete(markdownPanels, path)
	delete(markdownViews, path)
}

func iconButton(text, id string, ic lucide.Icon, variant fluidui.Variant, click func()) fluidui.Element {
	return fluidui.NewButton(text, fluidui.ButtonProps{
		Variant:  variant,
		IconOnly: true,
		Icons:    fluidui.IconSlots{Leading: ic},
		OnClick:  click,
	}).ID(id)
}

func setStatus(msg string) {
	statusMessage.Set(msg)
}

func toast(title, desc string) {
	if ideToaster != nil {
		_, _ = ideToaster.Add(fluidui.ToastOptions{Title: title, Description: desc, Duration: 2600000000})
	}
	setStatus(title)
}

// ---------- application layout ----------

func initLogo() {
	if logoBitmap != nil {
		return
	}
	img, _, err := image.Decode(bytes.NewReader(logoBytes))
	if err != nil {
		return
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err == nil {
		logoBitmap = bitmap
	}
}

func hDivider() fluidui.Element {
	return fluidui.FlexRow().Height(fluidui.Px(1)).NoShrink().Background(fluidui.Solid(fluidui.ColorBorder))
}

func vDivider() fluidui.Element {
	return fluidui.FlexColumn().Width(fluidui.Px(1)).NoShrink().Background(fluidui.Solid(fluidui.ColorBorder))
}

func buildIDE() fluidui.Element {
	initLogo()
	ideRoot, _ = os.Getwd()
	welcome := fluidui.FlexColumn(
		fluidui.FlexRow(
			func() fluidui.Element {
				if logoBitmap != nil {
					return fluidui.NewImage(fluidui.ImageProps{Image: logoBitmap, Fit: fluidui.ImageContain}).Width(fluidui.Px(44)).Height(fluidui.Px(44))
				}
				return fluidui.Text("▰").FontSize(32).Muted()
			}(),
			fluidui.FlexColumn(
				fluidui.NewTypography("Panda Editor", fluidui.TypographyProps{Style: fluidui.Heading1}),
				fluidui.NewTypography("Fast, native workspace for writing software.", fluidui.TypographyProps{Style: fluidui.Lead}),
			).Gap(4),
		).Align(fluidui.AlignCenter).Gap(14),
		fluidui.FlexRow(
			fluidui.NewButton("New File", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: icon("file-plus")}, OnClick: func() { openNewFileDialog() }}).Height(fluidui.Px(34)),
			fluidui.NewButton("Open File…", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: icon("folder-open")}, OnClick: func() { openFileDialog() }}).Height(fluidui.Px(34)),
			fluidui.NewButton("Quick Open", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: icon("search")}, OnClick: func() { quickOpenVisible.Set(true) }}).Height(fluidui.Px(34)),
			fluidui.NewButton("Commands", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: icon("terminal")}, OnClick: func() { paletteVisible.Set(true) }}).Height(fluidui.Px(34)),
		).Gap(8),
		fluidui.Text("Ctrl+P quick open   ·   Ctrl+Shift+P palette   ·   Ctrl+` terminal   ·   Ctrl+B sidebar   ·   Ctrl+G line").FontSize(12).Muted(),
	).Padding(48).Gap(18)

	ws, err := fluidui.NewWorkspace([]fluidui.DockPanel{
		{ID: "welcome", Title: "Welcome", Icon: icon("sparkles"), Content: welcome, Fill: true, Unclosable: true},
	}, fluidui.TabGroup("main", "welcome", "welcome"))
	if err != nil {
		panic(err)
	}
	ideWorkspace = ws

	// Terminal — deliberately close to the editor's neutral slate surfaces.
	termTheme := fluidui.TerminalDarkTheme()
	termTheme.Background = fluidui.RGB(0x0D1016)
	termTheme.Foreground = fluidui.RGB(0xDCE1EA)
	termTheme.Cursor = fluidui.RGB(0xA7D7A0)
	termElem := fluidui.NewTerminal(fluidui.TerminalOptions{
		ID: "ide-terminal",
		OnInput: func(s string) {
			if procStdin != nil {
				_, _ = procStdin.Write([]byte(s))
			}
		},
		Rows: 8, Columns: 190, FontSize: 13, Theme: &termTheme,
	}).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	termElem.Into(&termCtl)

	bottomPanel := bottomPanelView(termElem)

	// Toaster sits last so toasts draw above everything.
	toasterElem := fluidui.NewToaster(fluidui.ToasterOptions{ID: "ide-toaster", Position: fluidui.ToastBottomRight}).Into(&ideToaster)
	if ideToaster != nil {
		ideToaster.KeepFootClear(28)
	}

	root := fluidui.FlexColumn(
		topBar(),
		hDivider(),
		fluidui.FlexRow(
			activityBar(),
			vDivider(),
			sidebar(),
			vDivider().BindVisible(sidebarVisible),
			fluidui.FlexColumn(
				fluidui.FlexColumn().ID(workspaceHostID).Grow(1).MinHeight(fluidui.Px(0)),
			).Grow(1).MinHeight(fluidui.Px(0)),
		).Grow(1).MinHeight(fluidui.Px(0)),
		hDivider().BindVisible(bottomVisible),
		bottomPanel,
		hDivider(),
		statusBar(),
		quickOpenDialog(),
		paletteDialog(),
		newFileDialog(),
		newFolderDialog(),
		saveAsDialog(),
		renameDialog(),
		deleteDialog(),
		findReplaceDialog(),
		gotoDialog(),
		settingsDialog(),
		aboutDialog(),
		toasterElem,
	).Background(fluidui.Solid(fluidui.ColorBackground))

	return root
}

func menu(label string, options []fluidui.SelectOption) fluidui.Element {
	return fluidui.NewDropdownMenu(label, fluidui.DropdownMenuProps{
		Variant:  fluidui.Ghost,
		Options:  options,
		OnAction: func(value string) { runIDECommand(value) },
	})
}

func topBar() fluidui.Element {
	menuOptions := []fluidui.SelectOption{
		{Value: "file.new", Label: "New File", Shortcut: "Ctrl+N"},
		{Value: "file.open", Label: "Open File…", Shortcut: "Ctrl+O"},
		{Value: "file.save", Label: "Save", Shortcut: "Ctrl+S"},
		{Value: "file.saveAs", Label: "Save As…", Shortcut: "Ctrl+Shift+S"},
		{Value: "file.rename", Label: "Rename…"},
		{Value: "file.delete", Label: "Delete…"},
		{Value: "file.close", Label: "Close Editor", Shortcut: "Ctrl+W"},
		{Value: "sep1", Kind: fluidui.MenuSeparator},
		{Value: "edit.find", Label: "Find and Replace", Shortcut: "Ctrl+H"},
		{Value: "edit.goto", Label: "Go to Line…", Shortcut: "Ctrl+G"},
		{Value: "edit.comment", Label: "Toggle Line Comment", Shortcut: "Ctrl+/"},
		{Value: "edit.deleteLine", Label: "Delete Line", Shortcut: "Ctrl+Shift+K"},
		{Value: "sep2", Kind: fluidui.MenuSeparator},
		{Value: "view.sidebar", Label: "Toggle Sidebar", Shortcut: "Ctrl+B"},
		{Value: "view.terminal", Label: "Toggle Terminal", Shortcut: "Ctrl+`"},
		{Value: "view.search", Label: "Search in Files", Shortcut: "Ctrl+Shift+F"},
		{Value: "view.git", Label: "Source Control"},
		{Value: "settings.open", Label: "Settings", Shortcut: "Ctrl+,"},
		{Value: "sep3", Kind: fluidui.MenuSeparator},
		{Value: "run.build", Label: "Build"},
		{Value: "run.test", Label: "Test"},
		{Value: "sep4", Kind: fluidui.MenuSeparator},
		{Value: "help.about", Label: "About Panda Editor"},
	}
	menuButton := fluidui.NewDropdownMenu("☰", fluidui.DropdownMenuProps{
		Variant:  fluidui.Ghost,
		Options:  menuOptions,
		OnAction: func(v string) { runIDECommand(v) },
	}).ID("top-menus")

	brandMark := fluidui.Text("▰").FontSize(14).Muted()
	if logoBitmap != nil {
		brandMark = fluidui.NewImage(fluidui.ImageProps{Image: logoBitmap, Fit: fluidui.ImageContain}).
			Width(fluidui.Px(22)).Height(fluidui.Px(22))
	}
	brand := fluidui.FlexRow(
		brandMark,
		fluidui.Text("panda").FontSize(12).Weight(600),
		fluidui.Text("/").FontSize(11).Muted(),
		fluidui.Text(filepath.Base(ideRoot)).FontSize(12).Muted().Truncate(),
	).Align(fluidui.AlignCenter).Gap(6)

	return fluidui.FlexRow(
		fluidui.FlexRow(menuButton.Width(fluidui.Px(28)).Height(fluidui.Px(28)), brand).Align(fluidui.AlignCenter).Gap(6),
		fluidui.FlexRow(
			fluidui.NewButton("Search files or run command…", fluidui.ButtonProps{
				Variant: fluidui.Secondary,
				Icons:   fluidui.IconSlots{Leading: icon("search")},
				OnClick: func() { quickOpenVisible.Set(true) },
			}).ID("top-search").Basis(fluidui.Px(260)).Grow(1).MaxWidth(fluidui.Px(520)).Height(fluidui.Px(32)).
				Border(1, fluidui.Solid(fluidui.ColorBorder)).Radius(5),
			fluidui.Text("Ctrl+P").ID("top-search-hint").FontSize(10).Muted().
				Padding(2, 6).Background(fluidui.Solid(fluidui.ColorMuted)).Border(1, fluidui.Solid(fluidui.ColorBorder)).Radius(4),
		).Align(fluidui.AlignCenter).Gap(6).Grow(1).Justify(fluidui.JustifyCenter),
		fluidui.FlexRow(
			iconButton("Save File", "top-save", icon("save"), fluidui.Ghost, func() { saveActive() }).Width(fluidui.Px(28)).Height(fluidui.Px(28)),
			iconButton("Run", "top-run", icon("play"), fluidui.Ghost, func() {
				bottomVisible.Set(true)
				setBottomTab("terminal")
				runInTerminal("go run .")
			}).Width(fluidui.Px(28)).Height(fluidui.Px(28)),
			iconButton("Toggle Terminal", "top-terminal", icon("terminal"), fluidui.Ghost, func() {
				toggleTerminalPanel()
			}).Width(fluidui.Px(28)).Height(fluidui.Px(28)),
			iconButton("Toggle Sidebar", "top-sidebar", icon("panel-left"), fluidui.Ghost, func() {
				sidebarVisible.Set(!sidebarVisible.Get())
			}).Width(fluidui.Px(28)).Height(fluidui.Px(28)),
			iconButton("Settings", "top-settings", icon("settings"), fluidui.Ghost, func() {
				settingsVisible.Set(true)
			}).Width(fluidui.Px(28)).Height(fluidui.Px(28)),
		).Align(fluidui.AlignCenter).Gap(2),
	).Align(fluidui.AlignCenter).Padding(0, 14).Height(fluidui.Px(44)).Radius(0).
		Background(fluidui.Solid(fluidui.ColorCard))
}

func activityBar() fluidui.Element {
	item := func(key, text, iconName string) fluidui.Element {
		return iconButton(text, activityButtons[key], icon(iconName), fluidui.Ghost, func() {
			activeView.Set(key)
			sidebarVisible.Set(true)
			highlightActivity(key)
		}).Width(fluidui.Px(34)).Height(fluidui.Px(34)).Radius(7)
	}
	return fluidui.FlexColumn(
		item("explorer", "Explorer", "folder-open"),
		item("search", "Search", "search"),
		item("git", "Source Control", "git-branch"),
		item("run", "Run and Debug", "play"),
		item("extensions", "Extensions", "puzzle"),
		fluidui.FlexColumn().Grow(1),
		iconButton("Settings", "activity-settings", icon("settings"), fluidui.Ghost, func() {
			settingsVisible.Set(true)
		}).Width(fluidui.Px(34)).Height(fluidui.Px(34)).Radius(7),
	).Width(fluidui.Px(48)).NoShrink().Align(fluidui.AlignCenter).Padding(8, 0).Gap(6).
		Background(fluidui.Solid(fluidui.ColorSidebar))
}

func highlightActivity(key string) {
	if ideUI == nil {
		return
	}
	for k, id := range activityButtons {
		if w, ok := ideUI.Lookup(id); ok {
			if k == key {
				w.Variant = fluidui.Secondary
			} else {
				w.Variant = fluidui.Ghost
			}
		}
	}
}

func sidebar() fluidui.Element {
	pages := fluidui.Pages(activeView).ID("sidebar-pages").
		Page("explorer", explorerPage()).
		Page("search", searchPage()).
		Page("git", sourceControlPage()).
		Page("run", runPage()).
		Page("extensions", extensionsPage())
	return fluidui.FlexColumn(pages).Width(fluidui.Px(272)).NoShrink().MinHeight(fluidui.Px(0)).
		Background(fluidui.Solid(fluidui.ColorSidebar)).
		BindVisible(sidebarVisible)
}

func bottomPanelView(termElem fluidui.Element) fluidui.Element {
	tab := func(key, label, iconName string) fluidui.Element {
		return fluidui.NewButton(label, fluidui.ButtonProps{
			Variant: fluidui.Ghost,
			Icons:   fluidui.IconSlots{Leading: icon(iconName)},
			OnClick: func() { setBottomTab(key) },
		}).Height(fluidui.Px(28)).Padding(4, 10).ID("bottom-tab-" + key)
	}
	pages := fluidui.Pages(bottomTab).ID("bottom-pages").
		Page("terminal", fluidui.FlexColumn(termElem).Grow(1).MinHeight(fluidui.Px(0)).Padding(4)).
		Page("problems", problemsPanel()).
		Page("output", outputPanel())
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			tab("terminal", "Terminal", "terminal"),
			tab("problems", "Problems", "circle-alert"),
			tab("output", "Output", "file-text"),
			fluidui.FlexColumn().Grow(1),
			iconButton("Close Panel", "bottom-close", icon("x"), fluidui.Ghost, func() { bottomVisible.Set(false) }).
				Width(fluidui.Px(28)).Height(fluidui.Px(28)),
		).Align(fluidui.AlignCenter).Gap(4).Padding(0, 12).Height(fluidui.Px(38)).
			Background(fluidui.Solid(fluidui.ColorCard)),
		hDivider(),
		pages,
	).Height(fluidui.Px(200)).MinHeight(fluidui.Px(100)).BindVisible(bottomVisible).
		Background(fluidui.Solid(fluidui.ColorBackground))
}

func setBottomTab(key string) {
	bottomTab.Set(key)
	if ideUI == nil {
		return
	}
	for _, k := range []string{"terminal", "problems", "output"} {
		if w, ok := ideUI.Lookup("bottom-tab-" + k); ok {
			if k == key {
				w.Variant = fluidui.Secondary
			} else {
				w.Variant = fluidui.Ghost
			}
		}
	}
	if key == "terminal" {
		ideUI.Post(func() { _ = ideUI.Focus("ide-terminal") })
	}
}

func toggleTerminalPanel() {
	if !bottomVisible.Get() {
		setBottomTab("terminal")
		bottomVisible.Set(true)
		if ideUI != nil {
			ideUI.Post(func() { _ = ideUI.Focus("ide-terminal") })
		}
		return
	}
	bottomVisible.Set(false)
}

func panelHeader(title string, actions ...fluidui.Element) fluidui.Element {
	row := []fluidui.Element{fluidui.Text(strings.ToUpper(title)).FontSize(10).Weight(600).Muted().Grow(1)}
	row = append(row, actions...)
	return fluidui.FlexRow(row...).Align(fluidui.AlignCenter).Gap(2).Padding(0, 10).Height(fluidui.Px(34))
}

func explorerPage() fluidui.Element {
	abs, _ := filepath.Abs(ideRoot)
	treeElem := fluidui.NewTreeView(fluidui.TreeViewOptions{
		ID:        explorerID,
		Nodes:     buildFileNodes(ideRoot),
		Expanded:  []string{abs},
		RowHeight: 28,
		TextSize:  13,
		Indent:    16,
		Guides:    true,
		OnSelect: func(id string) {
			if st, err := os.Stat(id); err == nil && !st.IsDir() {
				openFile(id)
			}
		},
		OnActivate: func(id string) {
			if st, err := os.Stat(id); err == nil && !st.IsDir() {
				openFile(id)
			}
		},
	}).Grow(1).MinHeight(fluidui.Px(0))
	treeElem.Into(&explorerTree)

	return fluidui.FlexColumn(
		panelHeader("Explorer",
			iconButton("New File", "explorer-new-file", icon("file-plus"), fluidui.Ghost, func() { openNewFileDialog() }).Width(fluidui.Px(26)).Height(fluidui.Px(26)),
			iconButton("New Folder", "explorer-new-folder", icon("folder-plus"), fluidui.Ghost, func() { openNewFolderDialog() }).Width(fluidui.Px(26)).Height(fluidui.Px(26)),
			iconButton("Refresh", "explorer-refresh", icon("refresh-cw"), fluidui.Ghost, func() { refreshExplorer() }).Width(fluidui.Px(26)).Height(fluidui.Px(26)),
		),
		treeElem,
	).Grow(1).MinHeight(fluidui.Px(0))
}

func searchPage() fluidui.Element {
	return fluidui.FlexColumn(
		panelHeader("Search"),
		fluidui.FlexColumn(
			fluidui.Input().ID("search-input").Placeholder("Search in files").BindValue(searchQuery).Fluid().
				OnCommit(func(string) { runSearch() }),
			fluidui.FlexRow(
				fluidui.Checkbox().Checked(false).BindChecked(searchCase),
				fluidui.Text("Match case").FontSize(11).Muted(),
				fluidui.Checkbox().Checked(false).BindChecked(searchRegex),
				fluidui.Text("Regex").FontSize(11).Muted(),
				fluidui.Checkbox().Checked(false).BindChecked(searchWord),
				fluidui.Text("Whole word").FontSize(11).Muted(),
			).Align(fluidui.AlignCenter).Gap(6),
			fluidui.FlexRow(
				fluidui.FlexColumn().Grow(1),
				fluidui.Button("Search").Variant(fluidui.Secondary).OnClick(func() { runSearch() }),
			),
		).Padding(8, 10).Gap(8),
		fluidui.List(searchResults, func(m SearchMatch) fluidui.Element {
			rel, _ := filepath.Rel(ideRoot, m.Path)
			return fluidui.FlexColumn(
				fluidui.Text(filepath.Base(m.Path)+"  "+strconv.Itoa(m.Line)).FontSize(12).Weight(600),
				fluidui.Text(strings.TrimSpace(m.Text)).FontSize(11).Muted().Truncate(),
				fluidui.Text(rel).FontSize(10).Muted().Truncate(),
			).Gap(1).Padding(6, 4).OnClick(func() { openMatch(m) })
		}).Grow(1).MinHeight(fluidui.Px(0)),
	).Grow(1).MinHeight(fluidui.Px(0))
}

func sourceControlPage() fluidui.Element {
	return fluidui.FlexColumn(
		panelHeader("Source Control",
			iconButton("Refresh", "git-refresh", icon("refresh-cw"), fluidui.Ghost, func() { refreshGit() }),
		),
		fluidui.Text("").BindText(gitBranch).FontSize(13).Weight(600).Padding(4, 10),
		fluidui.Input().Placeholder("Message (Enter to commit)").BindValue(commitMessage).Fluid().
			OnCommit(func(string) { runGitCommit() }),
		fluidui.Button("Commit").Variant(fluidui.Secondary).OnClick(func() { runGitCommit() }).Margin(0, 10),
		fluidui.List(gitFiles, func(f GitFileStatus) fluidui.Element {
			status := f.Status
			if len(status) > 2 {
				status = status[:2]
			}
			return fluidui.FlexRow(
				fluidui.Text(status).FontSize(11).Weight(700).Width(fluidui.Px(26)),
				fluidui.Text(filepath.Base(f.Path)).FontSize(12).Truncate().Grow(1),
			).Align(fluidui.AlignCenter).Gap(6).Padding(4, 10).OnClick(func() { openFile(filepath.Join(ideRoot, f.Path)) })
		}).Grow(1).MinHeight(fluidui.Px(0)),
	).Grow(1).MinHeight(fluidui.Px(0)).Padding(0, 0).Gap(6)
}

func runPage() fluidui.Element {
	row := func(label, desc, command string) fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Button(label).Variant(fluidui.Secondary).OnClick(func() { runInTerminal(command) }),
			fluidui.Text(desc).FontSize(11).Muted(),
		).Gap(2).Padding(4, 0)
	}
	return fluidui.FlexColumn(
		panelHeader("Run and Debug"),
		fluidui.FlexColumn(
			row("Run Package", "go run .", "go run ."),
			row("Run Tests", "go test ./...", "go test ./..."),
			row("Build", "go build ./...", "go build ./..."),
			row("Git Status", "git status", "git status"),
			fluidui.Text("Commands are sent to the integrated terminal below.").FontSize(11).Muted(),
		).Padding(12, 10).Gap(12),
	).Grow(1)
}

func extensionsPage() fluidui.Element {
	ext := func(name, desc string, on bool) fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Text(name).FontSize(13).Weight(600).Grow(1),
				fluidui.Checkbox().Checked(on),
			).Align(fluidui.AlignCenter).Gap(8),
			fluidui.Text(desc).FontSize(11).Muted(),
		).Gap(2).Padding(8, 10).Background(fluidui.Solid(fluidui.ColorCard)).Radius(4)
	}
	return fluidui.FlexColumn(
		panelHeader("Extensions"),
		fluidui.FlexColumn(
			ext("Go", "Syntax highlighting, build and test integration.", true),
			ext("Markdown", "Document preview and syntax colours.", true),
			ext("Git", "Source control, status and diffs.", true),
			ext("Integrated Terminal", "GPU-rendered ANSI terminal.", true),
			ext("Slate Theme", "Panda Editor's native visual identity.", true),
		).Padding(10).Gap(8),
	).Grow(1)
}

func problemsPanel() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text("All clear").FontSize(13).Weight(600),
		fluidui.Text("No problems have been detected in the workspace.").FontSize(12).Muted(),
		fluidui.Text("Diagnostics will appear here while you work.").FontSize(11).Muted(),
	).Padding(16, 14).Gap(4).Grow(1)
}

func outputPanel() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text("Session output").FontSize(12).Weight(600).Muted(),
		fluidui.Text("").BindText(statusMessage).FontSize(12),
	).Padding(14).Gap(6).Grow(1)
}

func statusBar() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexRow(
			fluidui.Text("").BindText(gitBranch).FontSize(11).Weight(500),
			fluidui.Text("⊗ 0").FontSize(11).Muted(),
			fluidui.Text("⚠ 0").FontSize(11).Muted(),
		).Align(fluidui.AlignCenter).Gap(10),
		fluidui.Text("").BindText(statusMessage).FontSize(11).Muted().Truncate().Grow(1).Margin(0, 14),
		fluidui.FlexRow(
			fluidui.Text("").BindText(cursorReadout).FontSize(11).Muted(),
			fluidui.Text("Spaces: 4").FontSize(11).Muted(),
			fluidui.Text("UTF-8").FontSize(11).Muted(),
			fluidui.Text("LF").FontSize(11).Muted(),
			fluidui.Text("").BindText(languageReadout).FontSize(11).Weight(500),
		).Align(fluidui.AlignCenter).Gap(12),
	).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Height(fluidui.Px(24)).Padding(0, 10).
		Background(fluidui.Solid(fluidui.ColorCard))
}

// ---------- keyboard-accessible dialogs ----------

func quickOpenDialog() fluidui.Element {
	items := make([]fluidui.CommandItem, 0, 256)
	files := listWorkspaceFiles(ideRoot)
	for _, p := range files {
		rel, _ := filepath.Rel(ideRoot, p)
		items = append(items, fluidui.CommandItem{
			ID:    p,
			Text:  rel,
			Value: p,
			Group: "files",
			Icons: fluidui.IconSlots{Leading: icon("file-code")},
		})
	}
	cmd := fluidui.NewCommand(fluidui.CommandProps{
		Options: fluidui.CommandOptions{
			Items:       items,
			Groups:      []fluidui.CommandGroup{{ID: "files", Heading: "Files"}},
			Placeholder: "Search files by name",
			EmptyText:   "No files found",
		},
		OnSelect: func(sel fluidui.CommandSelection) {
			quickOpenVisible.Set(false)
			openFile(sel.Value)
		},
	}).ID("quick-command").Height(fluidui.Px(380)).Fluid()
	return fluidui.Dialog(cmd).ID("quick-dialog").Title("Quick Open").Description("Open a file in the workspace").
		BindOpen(quickOpenVisible)
}

func paletteDialog() fluidui.Element {
	items := []fluidui.CommandItem{
		{ID: "file.new", Text: "File: New File", Value: "file.new", Group: "file", Shortcut: "Ctrl+N", Icons: fluidui.IconSlots{Leading: icon("file-plus")}},
		{ID: "file.open", Text: "File: Open File…", Value: "file.open", Group: "file", Shortcut: "Ctrl+O"},
		{ID: "file.save", Text: "File: Save", Value: "file.save", Group: "file", Shortcut: "Ctrl+S", Icons: fluidui.IconSlots{Leading: icon("save")}},
		{ID: "file.saveAs", Text: "File: Save As…", Value: "file.saveAs", Group: "file", Shortcut: "Ctrl+Shift+S"},
		{ID: "file.rename", Text: "File: Rename…", Value: "file.rename", Group: "file"},
		{ID: "file.delete", Text: "File: Delete…", Value: "file.delete", Group: "file"},
		{ID: "file.close", Text: "File: Close Editor", Value: "file.close", Group: "file", Shortcut: "Ctrl+W"},
		{ID: "view.sidebar", Text: "View: Toggle Sidebar", Value: "view.sidebar", Group: "view", Shortcut: "Ctrl+B", Icons: fluidui.IconSlots{Leading: icon("panel-left")}},
		{ID: "view.terminal", Text: "View: Toggle Terminal", Value: "view.terminal", Group: "view", Shortcut: "Ctrl+`", Icons: fluidui.IconSlots{Leading: icon("terminal")}},
		{ID: "view.search", Text: "View: Search in Files", Value: "view.search", Group: "view", Shortcut: "Ctrl+Shift+F", Icons: fluidui.IconSlots{Leading: icon("search")}},
		{ID: "view.git", Text: "View: Source Control", Value: "view.git", Group: "view", Icons: fluidui.IconSlots{Leading: icon("git-branch")}},
		{ID: "edit.find", Text: "Edit: Find and Replace", Value: "edit.find", Group: "edit", Shortcut: "Ctrl+H"},
		{ID: "edit.goto", Text: "Edit: Go to Line…", Value: "edit.goto", Group: "edit", Shortcut: "Ctrl+G"},
		{ID: "edit.comment", Text: "Edit: Toggle Line Comment", Value: "edit.comment", Group: "edit", Shortcut: "Ctrl+/"},
		{ID: "edit.deleteLine", Text: "Edit: Delete Line", Value: "edit.deleteLine", Group: "edit", Shortcut: "Ctrl+Shift+K"},
		{ID: "run.build", Text: "Run: Build", Value: "run.build", Group: "run", Icons: fluidui.IconSlots{Leading: icon("package")}},
		{ID: "run.test", Text: "Run: Test", Value: "run.test", Group: "run", Icons: fluidui.IconSlots{Leading: icon("play")}},
		{ID: "settings.open", Text: "Preferences: Open Settings", Value: "settings.open", Group: "prefs", Shortcut: "Ctrl+,", Icons: fluidui.IconSlots{Leading: icon("settings")}},
		{ID: "help.about", Text: "Help: About Panda Editor", Value: "help.about", Group: "help"},
	}
	cmd := fluidui.NewCommand(fluidui.CommandProps{
		Options: fluidui.CommandOptions{
			Items: items,
			Groups: []fluidui.CommandGroup{
				{ID: "file", Heading: "File"},
				{ID: "edit", Heading: "Edit", SeparatorBefore: true},
				{ID: "view", Heading: "View", SeparatorBefore: true},
				{ID: "run", Heading: "Run", SeparatorBefore: true},
				{ID: "prefs", Heading: "Preferences", SeparatorBefore: true},
				{ID: "help", Heading: "Help", SeparatorBefore: true},
			},
			Placeholder: "Type a command name",
			EmptyText:   "No matching commands",
		},
		OnSelect: func(sel fluidui.CommandSelection) {
			paletteVisible.Set(false)
			runIDECommand(sel.Value)
		},
	}).ID("palette-command").Height(fluidui.Px(420)).Fluid()
	return fluidui.Dialog(cmd).ID("palette-dialog").Title("Command Palette").Description("Run a command").
		BindOpen(paletteVisible)
}

func runIDECommand(id string) {
	switch id {
	case "file.new":
		openNewFileDialog()
	case "file.open":
		openFileDialog()
	case "file.close":
		closeActive()
	case "edit.goto":
		openGotoDialog()
	case "edit.comment":
		toggleComment()
	case "edit.deleteLine":
		deleteCurrentLine()
	case "file.save":
		saveActive()
	case "file.saveAs":
		openSaveAsDialog()
	case "file.rename":
		openRenameDialog()
	case "file.delete":
		if ideActiveDoc != "" {
			deleteVisible.Set(true)
		}
	case "view.sidebar":
		sidebarVisible.Set(!sidebarVisible.Get())
	case "view.terminal":
		bottomVisible.Set(!bottomVisible.Get())
	case "view.search":
		activeView.Set("search")
		sidebarVisible.Set(true)
		highlightActivity("search")
	case "view.git":
		activeView.Set("git")
		sidebarVisible.Set(true)
		highlightActivity("git")
		refreshGit()
	case "edit.find":
		findVisible.Set(true)
	case "run.build":
		bottomVisible.Set(true)
		runInTerminal("go build ./...")
	case "run.test":
		bottomVisible.Set(true)
		runInTerminal("go test ./...")
	case "settings.open":
		settingsVisible.Set(true)
	case "help.about":
		aboutVisible.Set(true)
	}
}

func newFileDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("new-file-name").Placeholder("e.g. internal/new.go").BindValue(newFileName).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("new-file-dialog"),
			fluidui.Button("Create").CloseTarget("new-file-dialog").OnClick(func() { createFileFromDialog() }),
		).Gap(8),
	).ID("new-file-dialog").Title("New File").Description("Create a file in the workspace root").
		BindOpen(newFileVisible)
}

func newFolderDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("new-folder-name").Placeholder("e.g. internal/widgets").BindValue(newFolderName).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("new-folder-dialog"),
			fluidui.Button("Create").CloseTarget("new-folder-dialog").OnClick(func() { createFolderFromDialog() }),
		).Gap(8),
	).ID("new-folder-dialog").Title("New Folder").Description("Create a folder in the workspace root").
		BindOpen(newFolderVisible)
}

func saveAsDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("save-as-path").Placeholder("Path").BindValue(saveAsPath).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("save-as-dialog"),
			fluidui.Button("Save").CloseTarget("save-as-dialog").OnClick(func() { saveActiveAs(saveAsPath.Get()) }),
		).Gap(8),
	).ID("save-as-dialog").Title("Save As").Description("Save the current file to a new path").
		BindOpen(saveAsVisible)
}

func renameDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("rename-path").Placeholder("New name or path").BindValue(renamePath).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("rename-dialog"),
			fluidui.Button("Rename").CloseTarget("rename-dialog").OnClick(func() { renameActive(renamePath.Get()) }),
		).Gap(8),
	).ID("rename-dialog").Title("Rename File").Description("Rename the current file on disk").
		BindOpen(renameVisible)
}

func deleteDialog() fluidui.Element {
	return fluidui.AlertDialog(
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID("delete-cancel").Variant(fluidui.Outline).OnClick(func() { deleteVisible.Set(false) }),
			fluidui.Button("Delete").Variant(fluidui.Destructive).OnClick(func() { deleteActive() }),
		).Gap(8),
	).ID("delete-dialog").Title("Delete this file?").Description("This action cannot be undone.").
		CancelID("delete-cancel").BindOpen(deleteVisible)
}

func findReplaceDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("find-query").Placeholder("Find").BindValue(findQuery).Fluid(),
		fluidui.Input().ID("replace-query").Placeholder("Replace with").BindValue(replaceQuery).Fluid(),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("find-dialog"),
			fluidui.Button("Replace All").OnClick(func() { replaceAllInActive() }),
		).Gap(8),
	).ID("find-dialog").Title("Find and Replace").Description("Replace all matches in the current file").
		BindOpen(findVisible)
}

func gotoDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.Input().ID("goto-line").Placeholder("Line number").BindValue(gotoLine).Fluid().
			OnCommit(func(string) { jumpToGotoLine() }),
		fluidui.FlexRow(
			fluidui.Button("Cancel").Variant(fluidui.Outline).CloseTarget("goto-dialog"),
			fluidui.Button("Go").CloseTarget("goto-dialog").OnClick(func() { jumpToGotoLine() }),
		).Gap(8),
	).ID("goto-dialog").Title("Go to Line").Description("Jump to a line in the active file").
		BindOpen(gotoVisible)
}

func settingsDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.FlexColumn(
			fluidui.Text("Appearance").FontSize(12).Weight(700).Muted(),
			fluidui.FlexRow(
				fluidui.Button("Slate Dark").Variant(fluidui.Secondary).OnClick(func() {
					if ideApplyTheme != nil {
						ideApplyTheme(pandaFamily().Light, pandaFamily().Dark)
					}
					toast("Theme", "Slate dark applied")
				}),
				fluidui.Button("Slate Light").Variant(fluidui.Outline).OnClick(func() {
					if fam := pandaFamily(); ideApplyTheme != nil {
						ideApplyTheme(fam.Light, fam.Light)
					}
					toast("Theme", "Slate light applied")
				}),
			).Gap(8),
			fluidui.Text("Editor").FontSize(12).Weight(700).Muted().Margin(8, 0, 0, 0),
			fluidui.FlexRow(
				fluidui.Button("A−").Variant(fluidui.Outline).OnClick(func() { changeFontSize(-1) }),
				fluidui.Text("Font size").FontSize(12),
				fluidui.Button("A+").Variant(fluidui.Outline).OnClick(func() { changeFontSize(1) }),
			).Align(fluidui.AlignCenter).Gap(8),
			fluidui.FlexRow(
				fluidui.Switch().BindChecked(sidebarVisible),
				fluidui.Text("Show sidebar").FontSize(12),
			).Align(fluidui.AlignCenter).Gap(8),
			fluidui.FlexRow(
				fluidui.Switch().BindChecked(bottomVisible),
				fluidui.Text("Show bottom panel").FontSize(12),
			).Align(fluidui.AlignCenter).Gap(8),
		).Gap(12),
		fluidui.FlexRow(
			fluidui.Button("Close").Variant(fluidui.Outline).CloseTarget("settings-dialog"),
		),
	).ID("settings-dialog").Title("Settings").Width(fluidui.Px(460)).BindOpen(settingsVisible)
}

func aboutDialog() fluidui.Element {
	return fluidui.Dialog(
		fluidui.FlexColumn(
			fluidui.Text("PANDA EDITOR").FontSize(22).Weight(700),
			fluidui.Text("Version 3.0.0 · Wails 3.2.0 · FluidUI (GPU)").FontSize(12).Muted(),
			fluidui.Text("A native workspace for writing, running, and reviewing software.").FontSize(12),
		).Gap(6),
		fluidui.FlexRow(
			fluidui.Button("Close").Variant(fluidui.Outline).CloseTarget("about-dialog"),
		),
	).ID("about-dialog").Title("About").BindOpen(aboutVisible)
}

// ---------- file operations ----------

func refreshExplorer() {
	if explorerTree == nil {
		return
	}
	abs, _ := filepath.Abs(ideRoot)
	_ = explorerTree.SetTree(buildFileNodes(ideRoot), []string{abs})
}

func listWorkspaceFiles(root string) []string {
	var out []string
	skip := map[string]bool{".git": true, "node_modules": true, "bin": true, "vendor": true, "build": true, ".wails": true}
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if info.IsDir() {
			if path != root && (skip[info.Name()] || strings.HasPrefix(info.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Size() <= 2<<20 {
			out = append(out, path)
		}
		if len(out) >= 300 {
			return filepath.SkipAll
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func editorDisplayText(source string) (string, bool) {
	var out strings.Builder
	expanded := false
	for _, line := range strings.SplitAfter(source, "\n") {
		indent := 0
		for indent < len(line) && line[indent] == '\t' {
			indent++
		}
		if indent > 0 {
			expanded = true
			out.WriteString(strings.Repeat("    ", indent))
			out.WriteString(line[indent:])
		} else {
			out.WriteString(line)
		}
	}
	return out.String(), expanded
}

func editorDiskText(doc *openDoc) string {
	if doc == nil {
		return ""
	}
	text := doc.prop.Get()
	if !doc.expandTabs {
		return text
	}
	var out strings.Builder
	for _, line := range strings.SplitAfter(text, "\n") {
		spaces := 0
		for spaces+4 <= len(line) && line[spaces:spaces+4] == "    " {
			spaces += 4
		}
		if spaces > 0 {
			out.WriteString(strings.Repeat("\t", spaces/4))
			out.WriteString(line[spaces:])
		} else {
			out.WriteString(line)
		}
	}
	return out.String()
}

func openFile(path string) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	path = abs
	if d, ok := ideDocs[path]; ok {
		if ideWorkspace != nil {
			_ = ideWorkspace.Select(d.panelID)
		}
		ideActiveDoc = path
		updateActiveReadouts()
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		toast("Cannot open file", err.Error())
		return
	}
	sourceText := string(data)
	displayText, expandTabs := editorDisplayText(sourceText)
	ideDocSeq++
	doc := &openDoc{
		path:       path,
		title:      filepath.Base(path),
		panelID:    fmt.Sprintf("doc-panel-%d", ideDocSeq),
		editorID:   fmt.Sprintf("editor-%d", ideDocSeq),
		prop:       fluidui.NewProperty(displayText),
		savedText:  displayText,
		expandTabs: expandTabs,
	}
	ideDocs[path] = doc
	ideDocOrder = append(ideDocOrder, path)
	docIconName, docDetail, _ := fileIconInfo(doc.title, false)
	editor := fluidui.NewTextarea(fluidui.TextareaProps{LineNumbers: true, Value: displayText}).
		ID(doc.editorID).BindValue(doc.prop).WithSyntax(syntax.ForFilename(path)).
		FontSize(fontSize.Get()).
		OnChange(func(text string) { docChanged(doc, text) }).Fluid().Grow(1)
	crumbPath := strings.ReplaceAll(relToRoot(path), string(filepath.Separator), "  ›  ")
	crumbChildren := []fluidui.Element{
		fluidui.NewIcon(icon(docIconName), fluidui.IconOptions{}).Size(13, 13),
		fluidui.Text(crumbPath).FontSize(11).Muted().Truncate().Grow(1),
	}
	if docDetail != "" {
		crumbChildren = append(crumbChildren,
			fluidui.Text(docDetail).FontSize(9).Weight(600).Muted().
				Padding(1, 5).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(3),
		)
	}
	crumbChildren = append(crumbChildren,
		iconButton("Save File", doc.editorID+"-save", icon("save"), fluidui.Ghost, func() {
			ideActiveDoc = doc.path
			saveActive()
		}).Width(fluidui.Px(22)).Height(fluidui.Px(22)).Radius(4),
		iconButton("Close File", doc.editorID+"-close", icon("x"), fluidui.Ghost, func() {
			ideActiveDoc = doc.path
			closeActive()
		}).Width(fluidui.Px(22)).Height(fluidui.Px(22)).Radius(4),
	)
	crumb := fluidui.FlexRow(crumbChildren...).Align(fluidui.AlignCenter).Gap(6).
		Height(fluidui.Px(28)).Padding(0, 10).
		Background(fluidui.Solid(fluidui.ColorCard))
	content := fluidui.FlexColumn(crumb, hDivider(), editor).Grow(1).MinHeight(fluidui.Px(0))
	panel := fluidui.DockPanel{
		ID: doc.panelID, Title: doc.title, Icon: icon(docIconName), Content: content, Fill: true,
	}
	if ideWorkspace != nil {
		target := firstDockGroup(ideWorkspace.Layout().Root)
		if err := ideWorkspace.AddPanel(panel, fluidui.DockTarget{Node: target, Edge: fluidui.DockCenter}); err != nil {
			if err2 := ideWorkspace.AddPanel(panel, fluidui.DockTarget{}); err2 != nil {
				toast("Workspace error", err2.Error())
				return
			}
		}
		if isMarkdown(path) {
			var mdView *fluidui.MarkdownView
			previewID := doc.panelID + "-preview"
			mdElem := fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
				ID:   doc.panelID + "-md",
				Text: doc.prop.Get(),
			}).Into(&mdView).Fluid().Grow(1)
			preview := fluidui.DockPanel{
				ID: previewID, Title: doc.title + " · Preview", Content: mdElem, Fill: true,
			}
			grp := groupForPanel(ideWorkspace.Layout().Root, doc.panelID)
			if grp == "" {
				grp = firstDockGroup(ideWorkspace.Layout().Root)
			}
			if err := ideWorkspace.AddPanel(preview, fluidui.DockTarget{Node: grp, Edge: fluidui.DockRight}); err == nil {
				markdownViews[path] = mdView
				markdownPanels[path] = previewID
			}
		}
		_ = ideWorkspace.Select(doc.panelID)
	}
	ideActiveDoc = path
	updateActiveReadouts()
	setStatus("Opened " + relToRoot(path))
}

func docChanged(doc *openDoc, text string) {
	wasDirty := doc.dirty
	doc.dirty = text != doc.savedText
	if doc.dirty != wasDirty && ideWorkspace != nil {
		title := doc.title
		if doc.dirty {
			title = "● " + title
		}
		_ = ideWorkspace.SetTitle(doc.panelID, title)
	}
	if mv := markdownViews[doc.path]; mv != nil {
		_ = mv.SetText(text)
	}
	updateCursorReadout()
}

func updateActiveReadouts() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		languageReadout.Set("Plain Text")
		cursorReadout.Set("Ln 1, Col 1")
		return
	}
	lang := string(syntax.ForFilename(doc.path))
	if lang == "" {
		lang = "Plain Text"
	} else {
		lang = strings.ToUpper(lang[:1]) + lang[1:]
	}
	languageReadout.Set(lang)
	updateCursorReadout()
}

func updateCursorReadout() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil || ideUI == nil {
		return
	}
	anchor, caret, ok := ideUI.Selection(doc.editorID)
	if !ok {
		return
	}
	if caret < anchor {
		caret = anchor
	}
	text := doc.prop.Get()
	runes := []rune(text)
	if caret > len(runes) {
		caret = len(runes)
	}
	line, col := 1, 1
	for _, r := range runes[:caret] {
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	cursorReadout.Set(fmt.Sprintf("Ln %d, Col %d", line, col))
}

func relToRoot(path string) string {
	if rel, err := filepath.Rel(ideRoot, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return path
}

func saveActive() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		toast("Nothing to save", "Open a file first")
		return
	}
	if err := os.WriteFile(doc.path, []byte(editorDiskText(doc)), 0644); err != nil {
		toast("Save failed", err.Error())
		return
	}
	doc.savedText = doc.prop.Get()
	doc.dirty = false
	if ideWorkspace != nil {
		_ = ideWorkspace.SetTitle(doc.panelID, doc.title)
	}
	setStatus("Saved " + relToRoot(doc.path))
}

func saveActiveAs(path string) {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		toast("Nothing to save", "Open a file first")
		return
	}
	if path == "" {
		return
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(ideRoot, path)
	}
	if err := os.WriteFile(path, []byte(editorDiskText(doc)), 0644); err != nil {
		toast("Save failed", err.Error())
		return
	}
	doc.path = path
	doc.title = filepath.Base(path)
	doc.savedText = doc.prop.Get()
	doc.dirty = false
	if ideWorkspace != nil {
		_ = ideWorkspace.SetTitle(doc.panelID, doc.title)
	}
	refreshExplorer()
	setStatus("Saved as " + relToRoot(path))
}

func renameActive(newPath string) {
	doc := ideDocs[ideActiveDoc]
	if doc == nil || newPath == "" {
		return
	}
	if !filepath.IsAbs(newPath) {
		newPath = filepath.Join(ideRoot, newPath)
	}
	if err := os.Rename(doc.path, newPath); err != nil {
		toast("Rename failed", err.Error())
		return
	}
	oldPath := doc.path
	delete(ideDocs, doc.path)
	closeMarkdownPreview(oldPath)
	doc.path = newPath
	doc.title = filepath.Base(newPath)
	ideDocs[newPath] = doc
	for i, p := range ideDocOrder {
		if p == oldPath {
			ideDocOrder[i] = newPath
			break
		}
	}
	ideActiveDoc = newPath
	if ideWorkspace != nil {
		_ = ideWorkspace.SetTitle(doc.panelID, doc.title)
	}
	refreshExplorer()
	setStatus("Renamed to " + relToRoot(newPath))
}

func deleteActive() {
	deleteVisible.Set(false)
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	if err := os.Remove(doc.path); err != nil {
		toast("Delete failed", err.Error())
		return
	}
	if ideWorkspace != nil {
		_ = ideWorkspace.Close(doc.panelID)
	}
	closeMarkdownPreview(doc.path)
	delete(ideDocs, doc.path)
	for i, p := range ideDocOrder {
		if p == doc.path {
			ideDocOrder = append(ideDocOrder[:i], ideDocOrder[i+1:]...)
			break
		}
	}
	ideActiveDoc = ""
	refreshExplorer()
	setStatus("Deleted " + relToRoot(doc.path))
}

func openNewFileDialog() {
	newFileName.Set("")
	newFileVisible.Set(true)
}

func openNewFolderDialog() {
	newFolderName.Set("")
	newFolderVisible.Set(true)
}

func createFileFromDialog() {
	name := strings.TrimSpace(newFileName.Get())
	if name == "" {
		return
	}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(ideRoot, path)
	}
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		toast("Create failed", err.Error())
		return
	}
	refreshExplorer()
	openFile(path)
}

func createFolderFromDialog() {
	name := strings.TrimSpace(newFolderName.Get())
	if name == "" {
		return
	}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(ideRoot, path)
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		toast("Create failed", err.Error())
		return
	}
	refreshExplorer()
	setStatus("Created folder " + relToRoot(path))
}

func openSaveAsDialog() {
	doc := ideDocs[ideActiveDoc]
	path := ""
	if doc != nil {
		path = relToRoot(doc.path)
	}
	saveAsPath.Set(path)
	saveAsVisible.Set(true)
}

func openRenameDialog() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	renamePath.Set(relToRoot(doc.path))
	renameVisible.Set(true)
}

// ---------- search / git / run ----------

func runSearch() {
	q := searchQuery.Get()
	if strings.TrimSpace(q) == "" {
		searchResults.Set(nil)
		return
	}
	res, err := SearchWorkspace(ideRoot, q, SearchOptions{
		CaseSensitive: searchCase.Get(),
		Regex:         searchRegex.Get(),
		WholeWord:     searchWord.Get(),
		MaxResults:    200,
	})
	if err != nil {
		toast("Search failed", err.Error())
		return
	}
	searchResults.Set(res)
	setStatus(fmt.Sprintf("%d results for %q", len(res), q))
}

func openMatch(m SearchMatch) {
	openFile(m.Path)
	doc := ideDocs[m.Path]
	if doc == nil || ideUI == nil {
		return
	}
	// jump to 1-based line, start of line
	lines := strings.Split(doc.prop.Get(), "\n")
	offset := 0
	for i := 0; i < m.Line-1 && i < len(lines); i++ {
		offset += utf8.RuneCountInString(lines[i]) + 1
	}
	offset += m.Col
	_ = ideUI.Focus(doc.editorID)
	_ = ideUI.SetSelection(doc.editorID, offset, offset)
	updateCursorReadout()
}

func replaceAllInActive() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		findVisible.Set(false)
		return
	}
	q, repl := findQuery.Get(), replaceQuery.Get()
	if q == "" {
		return
	}
	count, err := ReplaceInFile(doc.path, q, repl, SearchOptions{
		CaseSensitive: searchCase.Get(),
		Regex:         searchRegex.Get(),
		WholeWord:     searchWord.Get(),
	})
	if err != nil {
		toast("Replace failed", err.Error())
		return
	}
	data, _ := os.ReadFile(doc.path)
	displayText, expandTabs := editorDisplayText(string(data))
	doc.prop.Set(displayText)
	doc.savedText = displayText
	doc.expandTabs = expandTabs
	doc.dirty = false
	if ideWorkspace != nil {
		_ = ideWorkspace.SetTitle(doc.panelID, doc.title)
	}
	findVisible.Set(false)
	toast("Replaced", fmt.Sprintf("%d matches in %s", count, doc.title))
}

func refreshGit() {
	st, err := GitStatusFor(ideRoot)
	if err != nil {
		gitRepoOK.Set(false)
		gitBranch.Set("no git")
		gitFiles.Set(nil)
		return
	}
	gitRepoOK.Set(true)
	gitBranch.Set(st.Branch)
	gitFiles.Set(st.Files)
}

func runGitCommit() {
	msg := strings.TrimSpace(commitMessage.Get())
	if msg == "" {
		toast("Commit message required", "Type a message first")
		return
	}
	if err := GitCommit(ideRoot, msg); err != nil {
		toast("Commit failed", err.Error())
		return
	}
	commitMessage.Set("")
	refreshGit()
	toast("Committed", msg)
}

func runInTerminal(command string) {
	setBottomTab("terminal")
	bottomVisible.Set(true)
	if procStdin == nil {
		startTerminal()
	}
	if ideUI != nil {
		ideUI.Post(func() { _ = ideUI.Focus("ide-terminal") })
	}
	setStatus("Running: " + command)
	if procStdin != nil {
		if _, err := procStdin.Write([]byte(command + "\r\n")); err != nil {
			setStatus("Terminal input failed")
		}
	} else {
		toast("Terminal not ready", "The shell could not be started")
	}
}

// ---------- VS Code-style commands ----------

func showSidebarView(key string) {
	activeView.Set(key)
	sidebarVisible.Set(true)
	highlightActivity(key)
}

func openGotoDialog() {
	gotoLine.Set("")
	gotoVisible.Set(true)
}

func jumpToGotoLine() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil || ideUI == nil {
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(gotoLine.Get()))
	if err != nil || n < 1 {
		return
	}
	lines := strings.Split(editorText(doc), "\n")
	if n > len(lines) {
		n = len(lines)
	}
	offset := 0
	for i := 0; i < n-1; i++ {
		offset += utf8.RuneCountInString(lines[i]) + 1
	}
	_ = ideUI.Focus(doc.editorID)
	_ = ideUI.SetSelection(doc.editorID, offset, offset)
	updateCursorReadout()
	setStatus(fmt.Sprintf("Go to line %d", n))
}

func openFileDialog() {
	if appHandle == nil {
		return
	}
	go func() {
		path, err := appHandle.Dialog.OpenFile().SetTitle("Open File").PromptForSingleSelection()
		if err != nil || path == "" {
			return
		}
		if ideUI != nil {
			ideUI.Post(func() { openFile(path) })
		}
	}()
}

func closeActive() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	if doc.dirty {
		toast("Unsaved changes", "Save the file before closing it")
		return
	}
	if ideWorkspace != nil {
		_ = ideWorkspace.Close(doc.panelID)
	}
	closeMarkdownPreview(doc.path)
	delete(ideDocs, doc.path)
	for i, p := range ideDocOrder {
		if p == doc.path {
			ideDocOrder = append(ideDocOrder[:i], ideDocOrder[i+1:]...)
			break
		}
	}
	ideActiveDoc = ""
	if len(ideDocOrder) > 0 {
		ideActiveDoc = ideDocOrder[len(ideDocOrder)-1]
		if next := ideDocs[ideActiveDoc]; next != nil && ideWorkspace != nil {
			_ = ideWorkspace.Select(next.panelID)
		}
	} else if ideWorkspace != nil {
		_ = ideWorkspace.Select("welcome")
	}
	updateActiveReadouts()
}

func switchTab(delta int) {
	if len(ideDocOrder) == 0 {
		return
	}
	idx := -1
	for i, p := range ideDocOrder {
		if p == ideActiveDoc {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = 0
	}
	idx = (idx + delta + len(ideDocOrder)) % len(ideDocOrder)
	path := ideDocOrder[idx]
	if doc := ideDocs[path]; doc != nil {
		ideActiveDoc = path
		if ideWorkspace != nil {
			_ = ideWorkspace.Select(doc.panelID)
		}
		updateActiveReadouts()
		if ideUI != nil {
			_ = ideUI.Focus(doc.editorID)
		}
	}
}

func editorText(doc *openDoc) string {
	if doc == nil {
		return ""
	}
	if ideUI != nil {
		if w, ok := ideUI.Lookup(doc.editorID); ok {
			return w.Text
		}
	}
	return doc.prop.Get()
}

func selectionRunes(doc *openDoc) (int, int, bool) {
	if doc == nil || ideUI == nil {
		return 0, 0, false
	}
	return ideUI.Selection(doc.editorID)
}

func lineBounds(runes []rune, pos int) (start, end int) {
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	start = pos
	for start > 0 && runes[start-1] != '\n' {
		start--
	}
	end = pos
	for end < len(runes) && runes[end] != '\n' {
		end++
	}
	return start, end
}

func replaceRange(doc *openDoc, start, end int, text string) {
	if ideUI == nil || doc == nil {
		return
	}
	_ = ideUI.ReplaceText(doc.editorID, start, end, text)
	docChanged(doc, editorText(doc))
}

func toggleComment() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	runes := []rune(editorText(doc))
	anchor, caret, ok := selectionRunes(doc)
	if !ok {
		return
	}
	lo, hi := anchor, caret
	if lo > hi {
		lo, hi = hi, lo
	}
	start, _ := lineBounds(runes, lo)
	_, end := lineBounds(runes, hi)
	block := string(runes[start:end])
	lines := strings.Split(block, "\n")
	allCommented := true
	hasContent := false
	for _, ln := range lines {
		t := strings.TrimLeft(ln, " \t")
		if t == "" {
			continue
		}
		hasContent = true
		if !strings.HasPrefix(t, "//") {
			allCommented = false
			break
		}
	}
	if !hasContent {
		return
	}
	for i, ln := range lines {
		indentLen := len(ln) - len(strings.TrimLeft(ln, " \t"))
		indent, rest := ln[:indentLen], ln[indentLen:]
		if allCommented {
			if strings.HasPrefix(rest, "// ") {
				rest = rest[3:]
			} else if strings.HasPrefix(rest, "//") {
				rest = rest[2:]
			}
		} else if rest != "" {
			rest = "// " + rest
		}
		lines[i] = indent + rest
	}
	newBlock := strings.Join(lines, "\n")
	replaceRange(doc, start, end, newBlock)
	_ = ideUI.SetSelection(doc.editorID, start, start+utf8.RuneCountInString(newBlock))
	updateCursorReadout()
}

func deleteCurrentLine() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	runes := []rune(editorText(doc))
	anchor, caret, ok := selectionRunes(doc)
	if !ok {
		return
	}
	if caret < anchor {
		anchor = caret
	}
	start, end := lineBounds(runes, anchor)
	if end < len(runes) && runes[end] == '\n' {
		end++
	}
	replaceRange(doc, start, end, "")
	_ = ideUI.SetSelection(doc.editorID, start, start)
	updateCursorReadout()
}

func moveLine(delta int) {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	runes := []rune(editorText(doc))
	_, caret, ok := selectionRunes(doc)
	if !ok {
		return
	}
	start, end := lineBounds(runes, caret)
	line := string(runes[start:end])
	if delta < 0 {
		if start == 0 {
			return
		}
		prevEnd := start - 1
		prevStart := prevEnd
		for prevStart > 0 && runes[prevStart-1] != '\n' {
			prevStart--
		}
		prev := string(runes[prevStart:prevEnd])
		replaceRange(doc, prevStart, end, line+"\n"+prev)
		newCaret := prevStart + utf8.RuneCountInString(line) + 1 + (caret - start)
		_ = ideUI.SetSelection(doc.editorID, newCaret, newCaret)
	} else {
		nextEnd := end
		if nextEnd < len(runes) && runes[nextEnd] == '\n' {
			nextEnd++
		}
		if nextEnd >= len(runes) {
			return
		}
		nEnd := nextEnd
		for nEnd < len(runes) && runes[nEnd] != '\n' {
			nEnd++
		}
		next := string(runes[nextEnd:nEnd])
		replaceRange(doc, start, nEnd, next+"\n"+line)
		newCaret := start + utf8.RuneCountInString(next) + 1 + (caret - start)
		_ = ideUI.SetSelection(doc.editorID, newCaret, newCaret)
	}
	updateCursorReadout()
}

func duplicateLine() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	runes := []rune(editorText(doc))
	_, caret, ok := selectionRunes(doc)
	if !ok {
		return
	}
	start, end := lineBounds(runes, caret)
	line := string(runes[start:end])
	insert := "\n" + line
	replaceRange(doc, end, end, insert)
	newCaret := caret + utf8.RuneCountInString(insert)
	_ = ideUI.SetSelection(doc.editorID, newCaret, newCaret)
	updateCursorReadout()
}

func selectCurrentLine() {
	doc := ideDocs[ideActiveDoc]
	if doc == nil {
		return
	}
	runes := []rune(editorText(doc))
	_, caret, ok := selectionRunes(doc)
	if !ok {
		return
	}
	start, end := lineBounds(runes, caret)
	_ = ideUI.SetSelection(doc.editorID, start, end)
	updateCursorReadout()
}

func changeFontSize(delta float64) {
	size := fontSize.Get() + delta
	if size < 10 {
		size = 10
	}
	if size > 24 {
		size = 24
	}
	fontSize.Set(size)
	if ideUI == nil {
		return
	}
	for _, doc := range ideDocs {
		if w, ok := ideUI.Lookup(doc.editorID); ok {
			w.Size = size
		}
	}
}
