package config

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// RenderHeader draws the main app banner and menu selections
func RenderHeader(activeTab int) string {
	var figure string
	if WindowWidth > SmallWidth {
		figure = `ＬＩＮＫＴＵＩ`
	}

	title := Styles.Title.Render(figure)

	tabNames := []string{"wifi", "bt", "vpn"}
	var tabs []string
	for i, name := range tabNames {
		if activeTab == i {
			tabs = append(tabs, Styles.ActiveTab.Render(name))
		} else {
			tabs = append(tabs, Styles.InactiveTab.Render(name))
		}
	}

	tabBox := Styles.TabsBox.Render("( " + strings.Join(tabs, " | ") + " )")
	header := lipgloss.JoinHorizontal(lipgloss.Bottom, title, tabBox)

	return lipgloss.NewStyle().
		Width(max(WindowWidth-4, 20)).
		Align(lipgloss.Center).
		PaddingBottom(1).
		Render(header)
}

func RenderHints(items []string, maxWidth int) string {
	if !ShowHints || WindowWidth <= SmallWidth || len(items) == 0 || maxWidth <= 0 {
		return ""
	}

	const sep = " | "
	var fit []string
	used := 0

	for _, item := range items {
		itemLen := len([]rune(item))
		needed := itemLen
		if len(fit) > 0 {
			needed += len(sep)
		}
		if used+needed > maxWidth {
			break
		}
		fit = append(fit, item)
		used += needed
	}

	if len(fit) == 0 {
		return ""
	}

	return Styles.Hints.
		Width(max(WindowWidth-4, 20)).
		Align(lipgloss.Center).
		Render(strings.Join(fit, sep))
}

func RenderTitledBox(title, content string, style lipgloss.Style) string {
	box := style.Render(content)
	if title == "" {
		return box
	}

	lines := strings.SplitN(box, "\n", 2)
	if len(lines) < 2 {
		return box
	}

	boxWidth := lipgloss.Width(lines[0])
	titleStr := Truncate(title, max(boxWidth-6, 1))
	fillLen := boxWidth - 5 - lipgloss.Width(titleStr)
	if fillLen < 1 {
		return box
	}

	borderColor := style.GetBorderTopForeground()
	borderStyle := lipgloss.NewStyle().Foreground(borderColor)
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(ColorAccent)).Bold(true)

	top := borderStyle.Render("╭─ ") +
		titleStyle.Render(titleStr) +
		borderStyle.Render(" "+strings.Repeat("─", fillLen)+"╮")

	return top + "\n" + lines[1]
}

func RenderAdapterTable(cols [][2]string) string {
	if len(cols) == 0 {
		return ""
	}

	innerWidth := max(WindowWidth-8, 1)
	for len(cols) > 1 && innerWidth/len(cols) < 6 {
		cols = cols[:len(cols)-1]
	}

	colWidth := max(innerWidth/len(cols), 1)
	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorMuted)).
		Bold(true).
		Width(colWidth).
		Align(lipgloss.Center)
	valueStyle := Styles.AdapterInfo.
		Width(colWidth).
		Align(lipgloss.Center)

	var headers, values []string
	for _, col := range cols {
		maxText := max(colWidth-1, 1)
		headers = append(headers, headerStyle.Render(Truncate(col[0], maxText)))
		values = append(values, valueStyle.Render(Truncate(col[1], maxText)))
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top, headers...),
		lipgloss.JoinHorizontal(lipgloss.Top, values...),
	)
}

func RenderPopup(title, content string) string {
	return RenderTitledBox(title, content, Styles.PopupStyle)
}

func RenderMenuPopup(title string, options []string, cursor int) string {
	innerWidth := max(Styles.PopupStyle.GetWidth()-8, 16)
	var rows []string
	for i, opt := range options {
		label := Truncate(opt, innerWidth-2)
		if cursor == i {
			rows = append(rows, Styles.HighlightText.Width(innerWidth).Render(" "+label))
		} else {
			rows = append(rows, lipgloss.NewStyle().Width(innerWidth).Render(" "+label))
		}
	}
	return RenderTitledBox(title, lipgloss.JoinVertical(lipgloss.Left, rows...), Styles.PopupStyle)
}

func RenderViewLayout(tableTitle, tableContent, adapterContent string, hints []string, adapterFocused bool, err error) string {
	var segments []string

	tableStyle := Styles.TableBox
	adapterStyle := Styles.AdapterBox
	if adapterFocused {
		adapterStyle = adapterStyle.BorderForeground(lipgloss.Color(ColorAccent))
	} else {
		tableStyle = tableStyle.BorderForeground(lipgloss.Color(ColorAccent))
	}

	if tableContent != "" {
		segments = append(segments, RenderTitledBox(tableTitle, tableContent, tableStyle))
	}

	if adapterContent != "" {
		segments = append(segments, adapterStyle.Render(adapterContent))
	}

	if err != nil {
		segments = append(segments, LogBlock(err.Error()))
	} else if h := RenderHints(hints, ContentWidth); h != "" {
		segments = append(segments, h)
	}

	return lipgloss.JoinVertical(lipgloss.Left, segments...)
}

func DividerBorder() string {
	if ColorDivider != "" {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(ColorDivider)).Render(strings.Repeat("─", WindowWidth-4))
	}
	return ""
}

func LogBlock(content string) string {
	truncated := Truncate(content, WindowWidth-6)

	return Styles.LogBox.Render(truncated)
}

// PlaceOverlay renders `popup` centered on top of `bg` using Lip Gloss v2.
func PlaceOverlay(bg, popup string) string {
	bgW, bgH := lipgloss.Width(bg), lipgloss.Height(bg)
	popupW, popupH := lipgloss.Width(popup), lipgloss.Height(popup)

	// Center math
	startX := (bgW - popupW) / 2
	startY := (bgH - popupH) / 2
	if startX < 0 {
		startX = 0
	}
	if startY < 0 {
		startY = 0
	}

	// 1. Create the popup layer first
	popupLayer := lipgloss.NewLayer(popup).
		X(startX).
		Y(startY).
		Z(1)

	// 2. Create the background layer standalone (pass nil or leave children empty)
	bgLayer := lipgloss.NewLayer(bg).X(0).Y(0)

	// 3. Explicitly attach the child layer to avoid the variadic unpacking panic
	bgLayer.AddLayers(popupLayer)

	// 4. Render using the root background container
	comp := lipgloss.NewCompositor(bgLayer)

	return comp.Render()
}
