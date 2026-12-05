package vpn

import (
	"fmt"

	"github.com/austinemk/linktui/pkg/config"

	"charm.land/lipgloss/v2"
)

func (m Model) View() string {
	if !m.NMStatus {
		return config.Styles.LogBox.Render("NewtorkManager service is not responding. Ensure 'NewtorkManager' is installed and bluetooth is running")
	}

	var tableTitle, table string
	switch m.UIState {
	case StateAddForm:
		tableTitle = "Add Tunnel"
		table = m.AddFormBlock()
	case StateImportFile:
		tableTitle = "Import Config"
		table = m.ImportFileBlock()
	default:
		tableTitle = "WireGuard List"
		table = m.Table.View()
	}

	background := config.RenderViewLayout(tableTitle, table, m.IPInfoBlock(), m.hintsList(), false, m.Err)

	if m.UIState == StateActionsMenu && len(m.Tunnels) > 0 {
		return config.PlaceOverlay(background, m.OptionsPopupBlock())
	}

	return background
}

func (m Model) AddFormBlock() string {
	var fLines []string
	fLines = append(fLines, config.Styles.Heading.Render("Create WireGuard Interface Profile"))

	fields := []struct {
		id    FormField
		label string
	}{
		{FieldProfileName, "Connection Name : "},
		{FieldInterfaceName, "Interface (wg0) : "},
		{FieldPrivateKey, "Private Key     : "},
		{FieldPeerEndpoint, "Peer Endpoint   : "},
		{FieldPeerPublicKey, "Peer Public Key : "},
	}

	for _, f := range fields {
		cursorPrefix := "  "
		if m.ActiveField == f.id {
			cursorPrefix = "> "
		}
		fLines = append(fLines, fmt.Sprintf("%s%s%s", cursorPrefix, f.label, m.FormInputs[f.id]))
	}

	doneRow := "  [ SUBMIT AND REGISTER ]"
	if m.ActiveField == FieldDone {
		doneRow = "> [ SUBMIT AND REGISTER ]"
	}
	fLines = append(fLines, "\n"+doneRow)
	return lipgloss.JoinVertical(lipgloss.Left, fLines...)
}

func (m Model) ImportFileBlock() string {
	var iLines []string
	iLines = append(iLines, config.Styles.Heading.Render("Select a File"))
	iLines = append(iLines, m.FilePicker.View())
	return lipgloss.JoinVertical(lipgloss.Left, iLines...)
}



func (m Model) OptionsPopupBlock() string {
	target := m.Tunnels[m.Table.Cursor()]
	actLabel := "Activate Link"
	if target.Active {
		actLabel = "Deactivate Link"
	}
	options := []string{actLabel, "Delete Profile"}

	var menuLines []string
	menuLines = append(menuLines, fmt.Sprintf("── Actions: %s ──", target.Name))
	for i, opt := range options {
		if m.MenuCursor == i {
			menuLines = append(menuLines, fmt.Sprintf(" > %s", opt))
		} else {
			menuLines = append(menuLines, fmt.Sprintf("   %s", opt))
		}
	}

	return config.Styles.PopupStyle.Render(lipgloss.JoinVertical(lipgloss.Center, menuLines...))
}

func (m Model) IPInfoBlock() string {
	lines := []string{"IP:"}
	if m.IPInfo != nil {
		lines = append(lines, m.IPInfo.PublicIP+",")

		if m.IPInfo.ISP != "" {
			lines = append(lines, " "+config.Truncate(m.IPInfo.ISP, 10)+",")
		}

		if m.IPInfo.City != "" {
			lines = append(lines, " "+config.Truncate(m.IPInfo.City, 10)+",")
		}

		if m.IPInfo.Country != "" {
			lines = append(lines, " "+config.Truncate(m.IPInfo.Country, 10))
		}
	}

	return config.Styles.AdapterInfo.Render(lipgloss.JoinHorizontal(lipgloss.Center, lines...))
}

func (m Model) hintsList() []string {
	switch m.UIState {
	case StateAddForm:
		return []string{"esc: back", "enter: submit"}
	case StateActionsMenu:
		return []string{"j/k: nav", "backspace: back"}
	case StateImportFile:
		return []string{"left/right: nav", "backspace: back"}
	default:
		return []string{"n: new", "i: import", "enter: actions", "p: IPinfo"}
	}
}
