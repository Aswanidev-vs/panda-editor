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
    "radius": "6px"
  },
  "light": {
    "background": "#FFFFFF",
    "foreground": "#181A20",
    "card": "#F5F6F8",
    "cardForeground": "#181A20",
    "popover": "#FFFFFF",
    "popoverForeground": "#181A20",
    "primary": "#3F7D3B",
    "primaryForeground": "#FFFFFF",
    "secondary": "#E9ECEF",
    "secondaryForeground": "#232730",
    "muted": "#F0F2F5",
    "mutedForeground": "#636A78",
    "accent": "#E3EFE2",
    "accentForeground": "#1D3B1B",
    "destructive": "#C93F35",
    "destructiveForeground": "#FFFFFF",
    "border": "#E1E4EA",
    "input": "#D7DCE4",
    "ring": "#3F7D3B",
    "sidebar": "#F3F4F6",
    "sidebarForeground": "#323742",
    "sidebarPrimary": "#3F7D3B",
    "sidebarPrimaryForeground": "#FFFFFF",
    "sidebarAccent": "#E3EFE2",
    "sidebarAccentForeground": "#1D3B1B",
    "sidebarBorder": "#E1E4EA",
    "sidebarRing": "#3F7D3B"
  },
  "dark": {
    "background": "#0F1115",
    "foreground": "#E6E8ED",
    "card": "#181A20",
    "cardForeground": "#E6E8ED",
    "popover": "#1D2028",
    "popoverForeground": "#E6E8ED",
    "primary": "#8FD08A",
    "primaryForeground": "#0D1A0E",
    "secondary": "#232732",
    "secondaryForeground": "#D8DCE5",
    "muted": "#1E2129",
    "mutedForeground": "#7D8494",
    "accent": "#232C24",
    "accentForeground": "#C8E6C3",
    "destructive": "#F07167",
    "destructiveForeground": "#1A0B09",
    "border": "#262A34",
    "input": "#2A2F3B",
    "ring": "#8FD08A",
    "sidebar": "#14161B",
    "sidebarForeground": "#B5BAC6",
    "sidebarPrimary": "#8FD08A",
    "sidebarPrimaryForeground": "#0D1A0E",
    "sidebarAccent": "#222630",
    "sidebarAccentForeground": "#E6E8ED",
    "sidebarBorder": "#262A34",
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
