package bluetooth

import (
	"fmt"

	"github.com/austinemk/linktui/pkg/config"

	"charm.land/lipgloss/v2"
)

func (m Model) View() string {
	if !m.BluezStatus {
		return config.Styles.LogBox.Render("bluez service is not responding. Ensure 'bluez' is installed and bluetooth is running")
	}

	title := "Paired Devices"
	if m.Scanning {
		title = "Discovered Devices"
	}

	background := config.RenderViewLayout(title, m.Table.View(), m.AdapterBlock(), m.hintsList(), m.AdapterFocused, m.Err)

	if m.UIState == StateActionsMenu {
		return config.PlaceOverlay(background, m.ActionsMenuBlock())
	}
	if m.UIState == StatePasskeyPrompt {
		return config.PlaceOverlay(background, m.PasskeyPromptBlock())
	}

	return background
}

func (m Model) AdapterBlock() string {
	power := map[bool]string{true: "on", false: "off"}[m.Adapter.Powered]
	discoverable := map[bool]string{true: "yes", false: "no"}[m.Adapter.Discoverable]
	pairable := map[bool]string{true: "yes", false: "no"}[m.Adapter.Pairable]
	scan := map[bool]string{true: "discovering", false: "idle"}[m.Scanning]

	cols := [][2]string{
		{"POWER", power},
	}
	if config.WindowWidth > config.SmallWidth {
		cols = append(cols,
			[2]string{"DISCOVERABLE", discoverable},
			[2]string{"PAIRABLE", pairable},
			[2]string{"SCAN", scan},
		)
	}

	return config.RenderAdapterTable(cols)
}

func (m Model) ActionsMenuBlock() string {
	var menuLines []string
	//menuLines = append(menuLines, lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s Options Menu", m.SelectedDev.Name)), "")

	for i, opt := range m.MenuOptions {
		if m.MenuCursor == i {
			menuLines = append(menuLines, config.Styles.HighlightText.Render(opt))
		} else {
			menuLines = append(menuLines, " "+opt+" ")
		}
	}

	return config.Styles.PopupStyle.Render(
		lipgloss.JoinVertical(
			lipgloss.Center,
			lipgloss.JoinVertical(lipgloss.Center, menuLines...),
			config.Styles.Hints.Render("\n\n esc/backspace: back up/down: nav"),
		),
	)
}

func (m Model) hintsList() []string {
	switch m.UIState {
	case StateActionsMenu:
		return []string{"j/k: nav", "backspace: back"}
	default:
		if m.AdapterFocused {
			return []string{"p: power", "d: discoverable", "b: pairable", "s: discover", "a: table"}
		}
		return []string{"j/k: nav", "enter: actions", "a: adapter"}
	}
}

// PasskeyPromptBlock builds a clean terminal layout block for the confirmation window
func (m Model) PasskeyPromptBlock() string {
	promptText := fmt.Sprintf("Pairing request from %s\nConfirm Passkey: %06d?", m.SelectedDev.Name, m.CurrentPasskey)

	var yesOpt, noOpt string

	// Apply active highlights depending on current selection position
	if m.MenuCursor == 0 {
		yesOpt = lipgloss.NewStyle().Background(lipgloss.Color("2")).Foreground(lipgloss.Color("15")).Bold(true).Render(" [ YES ] ")
		noOpt = lipgloss.NewStyle().Render("  No  ")
	} else {
		yesOpt = lipgloss.NewStyle().Render("  Yes  ")
		noOpt = lipgloss.NewStyle().Background(lipgloss.Color("9")).Foreground(lipgloss.Color("15")).Bold(true).Render(" [ NO ] ")
	}

	buttons := lipgloss.JoinHorizontal(lipgloss.Center, yesOpt, "    ", noOpt)

	popupContent := lipgloss.JoinVertical(
		lipgloss.Center,
		lipgloss.NewStyle().Bold(true).Render(promptText),
		"",
		buttons,
	)

	// Wrap inside your structural config BoxStyle
	return config.Styles.PopupStyle.Render(popupContent)
}
