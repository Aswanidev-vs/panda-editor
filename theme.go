package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// pandaFamily is Panda Editor's visual identity: "Graphite & Sage".
// Sharp GPUI-inspired layered graphite surfaces, subtle 1px hairlines, soft sage accent.
const pandaThemeJSON = `{
  "extends": "borealis",
  "tokens": {
    "radius": "10px"
  },
  "light": {
    "background": "#F7F8FA",
    "foreground": "#181A20",
    "card": "#FFFFFF",
    "cardForeground": "#181A20",
    "popover": "#FFFFFF",
    "popoverForeground": "#181A20",
    "primary": "#3F7D3B",
    "primaryForeground": "#FFFFFF",
    "secondary": "#E9ECEF",
    "secondaryForeground": "#232730",
    "muted": "#F0F2F5",
    "mutedForeground": "#5F6675",
    "accent": "#E3EFE2",
    "accentForeground": "#1D3B1B",
    "destructive": "#C93F35",
    "destructiveForeground": "#FFFFFF",
    "border": "#DCE1E8",
    "input": "#D7DCE4",
    "ring": "#3F7D3B",
    "sidebar": "#F1F3F6",
    "sidebarForeground": "#323742",
    "sidebarPrimary": "#3F7D3B",
    "sidebarPrimaryForeground": "#FFFFFF",
    "sidebarAccent": "#E3EFE2",
    "sidebarAccentForeground": "#1D3B1B",
    "sidebarBorder": "#DCE1E8",
    "sidebarRing": "#3F7D3B"
  },
  "dark": {
    "background": "#0F1115E6",
    "foreground": "#E6E8ED",
    "card": "#181A20E6",
    "cardForeground": "#E6E8ED",
    "popover": "#1D2028F5",
    "popoverForeground": "#E6E8ED",
    "primary": "#8FD08A",
    "primaryForeground": "#0D1A0E",
    "secondary": "#232732E6",
    "secondaryForeground": "#D8DCE5",
    "muted": "#1E2129D9",
    "mutedForeground": "#8E94A6",
    "accent": "#232C24E6",
    "accentForeground": "#C8E6C3",
    "destructive": "#F07167",
    "destructiveForeground": "#1A0B09",
    "border": "#2A2F3C",
    "input": "#2A2F3C",
    "ring": "#8FD08A",
    "sidebar": "#14161BD9",
    "sidebarForeground": "#B5BAC6",
    "sidebarPrimary": "#8FD08A",
    "sidebarPrimaryForeground": "#0D1A0E",
    "sidebarAccent": "#222630",
    "sidebarAccentForeground": "#E6E8ED",
    "sidebarBorder": "#2A2F3C",
    "sidebarRing": "#8FD08A"
  }
}`

func pandaFamily() skins.Family {
	fam, err := skins.ParseTheme("panda", []byte(pandaThemeJSON))
	if err != nil {
		log.Printf("panda theme parse: %v", err)
		if fallback, ok := skins.Lookup(skins.Borealis); ok {
			return fallback
		}
	}
	return fam
}
