// Package config for app configurations
package config

import "strings"

// Enforced window constraint thresholds
var (
	WindowWidth  = 75
	WindowHeight = 25
)

var (
	SmallWidth = 30
)

var (
	MinWindowWidth  = 32
	MinWindowHeight = 14
	MaxWindowWidth  = 80
	MaxWindowHeight = 30
)

// All dependent layout items MUST be vars so they can be recalculated
var (
	ContentHeight         = WindowHeight - 5
	ContentWidth          = WindowWidth - 4
	)

// Header
var (
	HeaderSpacing = (WindowWidth - 20) / 8
)

// Popup box layout variables
var (
	PopupWidth  = (ContentWidth * 3) / 5
	PopupHeight = ContentHeight / 2
)


// booleans
 var (
	 ShowHints = true
)


// RecalculateDimensions updates all internal layout metrics based on current WindowWidth / WindowHeight
func RecalculateDimensions() {
	ContentHeight = max(WindowHeight - 5, 8)

	ContentWidth = WindowWidth - 4
	HeaderSpacing = (WindowWidth - 20) / 8	

	PopupWidth = (ContentWidth * 3) / 5
	PopupHeight = ContentHeight / 3
}

func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}

	for i := max; i > max/3; i-- {
		switch runes[i-1] {
		case ' ', '_', '-', '.':
			return strings.TrimRight(string(runes[:i-1]), " _-.")
		}
	}

	return string(runes[:max])
}
