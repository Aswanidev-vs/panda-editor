package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// pandaFamily is Panda Editor's visual identity: a quiet native workspace.
// Neutral slate surfaces, platform-like cobalt actions, and restrained rules
// keep the chrome subordinate to the code.
const pandaThemeJSON = `{
  "extends": "australis",
  "tokens": {
    "radius": "4px"
  },
  "light": {
    "background": "#F3F5F7",
    "foreground": "#1D232B",
    "card": "#FFFFFF",
    "cardForeground": "#1D232B",
    "popover": "#FFFFFF",
    "popoverForeground": "#1D232B",
    "primary": "#2563C7",
    "primaryForeground": "#FFFFFF",
    "secondary": "#E9EDF2",
    "secondaryForeground": "#334155",
    "muted": "#EEF1F4",
    "mutedForeground": "#657080",
    "accent": "#DCE8FA",
    "accentForeground": "#1F4F98",
    "destructive": "#B42318",
    "destructiveForeground": "#FFFFFF",
    "border": "#D6DCE5",
    "input": "#C8D0DB",
    "ring": "#2563C7",
    "sidebar": "#E8ECF1",
    "sidebarForeground": "#27313D",
    "sidebarPrimary": "#2563C7",
    "sidebarPrimaryForeground": "#FFFFFF",
    "sidebarAccent": "#DCE7F6",
    "sidebarAccentForeground": "#1F4F98",
    "sidebarBorder": "#D2D9E2",
    "sidebarRing": "#2563C7"
  },
  "dark": {
    "background": "#16191D",
    "foreground": "#E8ECF1",
    "card": "#1C2025",
    "cardForeground": "#E8ECF1",
    "popover": "#242A31",
    "popoverForeground": "#E8ECF1",
    "primary": "#6AA2F8",
    "primaryForeground": "#0E1A2E",
    "secondary": "#252B33",
    "secondaryForeground": "#D5DCE5",
    "muted": "#20252B",
    "mutedForeground": "#9DA7B4",
    "accent": "#253A59",
    "accentForeground": "#C7DDFF",
    "destructive": "#F07C72",
    "destructiveForeground": "#FFFFFF",
    "border": "#303741",
    "input": "#39424D",
    "ring": "#6AA2F8",
    "sidebar": "#121519",
    "sidebarForeground": "#C7CFDA",
    "sidebarPrimary": "#6AA2F8",
    "sidebarPrimaryForeground": "#0E1A2E",
    "sidebarAccent": "#202A37",
    "sidebarAccentForeground": "#C7DDFF",
    "sidebarBorder": "#29313A",
    "sidebarRing": "#6AA2F8"
  }
}`

func pandaFamily() skins.Family {
	fam, err := skins.ParseTheme("panda", []byte(pandaThemeJSON))
	if err != nil {
		log.Printf("panda theme parse: %v", err)
		if fallback, ok := skins.Lookup(skins.Australis); ok {
			return fallback
		}
	}
	return fam
}
