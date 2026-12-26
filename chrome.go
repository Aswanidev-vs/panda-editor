package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// cardWithMotion is a compact welcome-page card with a title, supporting copy,
// and the shared entrance motion.
func cardWithMotion(title, body string) fluidui.Element {
	return fluidui.Card(
		fluidui.NewTypography(title, fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewTypography(body, fluidui.TypographyProps{Style: fluidui.MutedText}),
	).Padding(16).Gap(6).WithAnimationPreset("fadeInUp")
}

// modernWelcome builds the start page for an empty workspace.
func modernWelcome() fluidui.Element {
	header := []fluidui.Element{}
	if logoBitmap != nil {
		header = append(header, fluidui.NewImage(fluidui.ImageProps{
			Image: logoBitmap,
			Fit:   fluidui.ImageContain,
		}).Width(fluidui.Px(48)).Height(fluidui.Px(48)).NoShrink())
	}
	header = append(header, fluidui.FlexColumn(
		fluidui.NewTypography("Panda Editor", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Fast, native workspace for writing software.", fluidui.TypographyProps{Style: fluidui.Lead}),
	).Gap(4).Grow(1).MinWidth(fluidui.Px(0)))

	hero := fluidui.Card(
		fluidui.FlexRow(header...).Align(fluidui.AlignCenter).Gap(16),
		fluidui.FlexRow(
			fluidui.NewButton("New File", fluidui.ButtonProps{
				Icons:   fluidui.IconSlots{Leading: icon("file-plus")},
				OnClick: func() { openNewFileDialog() },
			}).Height(fluidui.Px(34)),
			fluidui.NewButton("Open File…", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: icon("folder-open")},
				OnClick: func() { openFileDialog() },
			}).Height(fluidui.Px(34)),
			fluidui.NewButton("Quick Open", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: icon("search")},
				OnClick: func() { quickOpenVisible.Set(true) },
			}).Height(fluidui.Px(34)),
			fluidui.NewButton("Commands", fluidui.ButtonProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: icon("command")},
				OnClick: func() { paletteVisible.Set(true) },
			}).Height(fluidui.Px(34)),
		).Gap(8).Wrap(fluidui.Wrap),
	).Padding(28, 30).Gap(18).WithAnimationPreset("fadeInUp")

	features := fluidui.FlexRow(
		cardWithMotion("Command palette", "Ctrl+Shift+P — find and run any editor command.").
			Grow(1).Basis(fluidui.Px(0)),
		cardWithMotion("Integrated terminal", "Ctrl+` — open a native terminal beside your files.").
			Grow(1).Basis(fluidui.Px(0)),
		cardWithMotion("Quick open", "Ctrl+P — jump straight to any file in the workspace.").
			Grow(1).Basis(fluidui.Px(0)),
	).Gap(12).Align(fluidui.AlignStretch)

	return fluidui.FlexColumn(hero, features).Padding(44).Gap(16)
}

// modernBottomPanel shows the terminal, problems, and output panels in a
// built-in line-style Tabs control.
func modernBottomPanel(termElem fluidui.Element) fluidui.Element {
	terminal := fluidui.FlexColumn(termElem).Grow(1).MinHeight(fluidui.Px(0)).Padding(6)
	return fluidui.Tabs().
		ID("bottom-tabs").
		Value("terminal").
		BindValue(bottomTab).
		Variant(fluidui.Line).
		Tab("terminal", "Terminal", terminal).
		Tab("problems", "Problems", problemsPanel()).
		Tab("output", "Output", outputPanel()).
		TabsToolbar(
			iconButton("Close Panel", "bottom-close", icon("x"), fluidui.Ghost, func() { bottomVisible.Set(false) }).
				Width(fluidui.Px(28)).Height(fluidui.Px(28)),
		).
		Height(fluidui.Px(210)).
		MinHeight(fluidui.Px(100)).
		BindVisible(bottomVisible).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Radius(0)
}

// sidebarSceneTransition slides one sidebar page out as the next comes in.
func sidebarSceneTransition() fluidui.SceneTransition {
	return fluidui.SceneTransition{
		Effect: fluidui.TransitionSlide,
		Angle:  90,
		Timing: fluidui.Transition{Duration: .24, Easing: fluidui.EaseInOut},
	}
}
