package wifi

import (
	"github.com/austinemk/linktui/pkg/config"

	"charm.land/lipgloss/v2"
)

func (m Model) View() string {
	if !m.NMStatus {
		return config.Styles.LogBox.Render("NewtorkManager service is not responding. Ensure 'NewtorkManager' is installed and bluetooth is running")
	}

	title := "Saved Networks"
	if m.Scanning {
		title = "Nearby Access Points"
	}

	background := config.RenderViewLayout(title, m.Table.View(), m.adapterBlock(), m.hintsList(), m.AdapterFocused, m.Err)

	if m.UIState == StatePasswordInput {
		return config.PlaceOverlay(background, m.PasswordBlock())
	}
	if m.UIState == StateSavedActionsMenu {
		return config.PlaceOverlay(background, m.OptionsBlock())
	}

	return background
}
func (m Model) adapterBlock() string {
	power := map[bool]string{true: "on", false: "off"}[m.Adapter.Enabled]
	status := "disconnected"
	if m.Adapter.State == "Connected" {
		status = "connected"
	}
	scan := map[bool]string{true: "scanning", false: "idle"}[m.Scanning]

	cols := [][2]string{
		{"INTERFACE", m.Adapter.Interface},
		{"POWER", power},
		{"STATUS", status},
	}
	if config.WindowWidth > config.SmallWidth {
		cols = append(cols, [2]string{"SCAN", scan})
	}

	return config.RenderAdapterTable(cols)
}

func (m Model) PasswordBlock() string {
		return config.Styles.PopupStyle.Render(
		lipgloss.JoinVertical(lipgloss.Center, 
	"password", string(m.PassInput.View()),
	),)
}

func (m Model) OptionsBlock() string {
	options := []string{"autoconnect/off", "forget"}
	var menuLines []string
	/*menuLines = append(menuLines, lipgloss.NewStyle().Render(fmt.Sprintf("%s options", m.SelectedSaved.Name)))*/
	for i, opt := range options {
		if m.MenuCursor == i {
			menuLines = append(menuLines, config.Styles.HighlightText.Render(opt))
		} else {
			menuLines = append(menuLines, opt)
		}
	}
	popup := config.Styles.PopupStyle.Render(lipgloss.JoinVertical(lipgloss.Center, menuLines...))
	return popup
}

func (m Model) hintsList() []string {
	switch m.UIState {
	case StatePasswordInput:
		return []string{"esc: close", "enter: submit"}
	case StateSavedActionsMenu:
		return []string{"j/k: nav", "backspace: back"}
	default:
		if m.AdapterFocused {
			scanHint := "s: scan"
			if m.Scanning {
				scanHint = "s: scan off"
			}
			return []string{"p: power", scanHint, "a: table"}
		}
		actionHint := "enter: options"
		if m.Scanning {
			actionHint = "enter: connect"
		}
		return []string{"j/k: nav", actionHint, "a: adapter"}
	}
}
