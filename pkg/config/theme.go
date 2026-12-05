package config

import (
	"charm.land/lipgloss/v2"
)

// CustomStyles aggregates the look and feel elements of netui
type CustomStyles struct {
	Container     lipgloss.Style
	TableBox      lipgloss.Style
	AdapterBox    lipgloss.Style
	Title         lipgloss.Style
	Heading       lipgloss.Style
	LogBox        lipgloss.Style
	ActiveTab     lipgloss.Style
	InactiveTab   lipgloss.Style
	TabsBox       lipgloss.Style
	BodyText      lipgloss.Style
	PopupStyle    lipgloss.Style
	HighlightText lipgloss.Style
	CursorColor   lipgloss.Style
	Hints         lipgloss.Style
	AdapterInfo   lipgloss.Style
}

// Styles is the globally accessible style blueprint
var Styles CustomStyles

// Color variables that will be populated by defaults or TOML
var (
	ColorForeground          = ""
	ColorBackground          = ""
	ColorBorder              = "8"
	ColorAccent              = "6"
	ColorMuted               = "8"
	ColorHighlight           = "1"
	ColorHighlightBackground = "8"
	ColorPopupBackground     = ""
	ColorLogBackground       = "#eba0ac"
	ColorCursor              = "#3B82F6"
	ColorDivider             = "8"
)

// InitStyles constructs the styles dynamically (Renamed from init)
func InitStyles() {
	Styles.Container = lipgloss.NewStyle().
		Padding(0, 1).
		Width(WindowWidth)

	if ColorForeground != "" {
		Styles.Container = Styles.Container.Foreground(lipgloss.Color(ColorForeground))
	}
	if ColorBackground != "" {
		Styles.Container = Styles.Container.Background(lipgloss.Color(ColorBackground))
	}

	boxWidth := max(WindowWidth-4, 1)
	Styles.TableBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(ColorBorder)).
		Padding(0, 1).
		Width(boxWidth)

	Styles.AdapterBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(ColorBorder)).
		Padding(0, 1).
		Width(boxWidth)

	// Banner titles
	Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorAccent)).
		Bold(true).
		Padding(0, 1)

		// Contextual Headers
	Styles.Heading = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorMuted)).
		Underline(true).
		Bold(true).
		BorderBottom(true).
		Italic(true)

	Styles.LogBox = lipgloss.NewStyle().
		Background(lipgloss.Color(ColorLogBackground)).
		Padding(0, 1).
		Foreground(lipgloss.Color("#1e1e2e")).
		Bold(true).
		Width(WindowWidth - 4).
		AlignHorizontal(lipgloss.Center)

	// Tab structures
	Styles.ActiveTab = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorAccent)).
		Bold(true)

	Styles.InactiveTab = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorMuted)).
		Bold(true)

	Styles.TabsBox = lipgloss.NewStyle().
		Padding(0, 1).
		AlignHorizontal(lipgloss.Center)

	// popup  structures
	Styles.PopupStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(ColorAccent)).
		Padding(1, 3).
		Width(min(max(ContentWidth-8, 24), 48)).
		Align(lipgloss.Center, lipgloss.Center)

	if ColorPopupBackground != "" {
		Styles.PopupStyle = Styles.PopupStyle.Background(lipgloss.Color(ColorPopupBackground))
	}

	// highlight structures
	Styles.HighlightText = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(ColorHighlight)).
		Padding(0, 1)

	if ColorHighlightBackground != "" {
		Styles.HighlightText = Styles.HighlightText.Background(lipgloss.Color(ColorHighlightBackground))
	}

	Styles.CursorColor = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorCursor))

	Styles.Hints = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorMuted)).
		Bold(true)

	Styles.AdapterInfo = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorAccent)).Width(WindowWidth - 4).AlignHorizontal(lipgloss.Center)
}
