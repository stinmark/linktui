package bluetooth

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/austinemk/linktui/pkg/config"
)

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	// 2. State-based Structural Intercepts
	switch m.UIState {
	case StateActionsMenu:
		return m.handleActionsMenu(msg)
	case StatePasskeyPrompt:
		return m.handlePasskeyPrompt(msg)
	}

	// 3. Normal State Core Navigation Loop
	switch msg := msg.(type) {
	case BluezStatusMsg:
		m.BluezStatus = bool(msg)
	case InfoLoadedMsg:
		return m.handleInfoLoaded(msg)

	case ScanFinishedMsg:
		return m.handleScanFinished(msg)

	case TickMsg:
		return m.handleTick()

	case AdapterToggledMsg:
		return m.handleAdapterOrActionSuccess()

	case PasskeyRequestMsg:
		m.UIState = StatePasskeyPrompt
		m.SelectedDev = msg.Device
		m.CurrentPasskey = msg.Passkey
		m.ActiveRespChan = msg.ResponseChan
		m.MenuCursor = 0 // Default to highlight 'Yes'
		return m, nil

	case ActionSuccessMsg:
		if m.Scanning {
			return m, tea.Batch(
				ContinueDiscoveryCmd(),
				FetchAdapterInfoCmd(),
			)
		}
		return m, tea.Batch(
			LoadPairedDevicesCmd(),
			FetchAdapterInfoCmd(),
		)
	case AdapterInfoLoadedMsg:
		m.Adapter = AdapterInfo(msg)
		return m, nil

	case ErrMsg:
		m.Err = msg
		m.LogID++
		return m, func() tea.Msg {
			time.Sleep(4 * time.Second) // Display duration before auto-removal
			return ClearLogMsg{ID: m.LogID}
		}
	case ClearLogMsg:
		if msg.ID == m.LogID {
			m.Err = nil
		}
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	}

	// Fallback only
	var cmd tea.Cmd
	m.Table, cmd = m.Table.Update(msg)
	return m, cmd
}

// syncTableRows maps data structures onto bubbletea table UI dimensions
func (m *Model) syncTableRows() {
	var rows []table.Row
	m.Table.SetRows(nil)

	tableWidth := max(config.ContentWidth-4, 1)
	m.Table.SetWidth(tableWidth)
	m.Table.SetHeight(config.ContentHeight - 5)

	usable := max(tableWidth-8, 4)
	iconCol := 2
	battCol := 5
	macCol := min(17, max(usable/3, 6))
	nameCol := max(usable-iconCol-macCol-battCol, 4)

	m.Table.SetColumns([]table.Column{
		{Title: "", Width: iconCol},
		{Title: "", Width: nameCol},
		{Title: "", Width: macCol},
		{Title: "", Width: battCol},
	})

	for _, dev := range m.Devices {
		statusIcon := dev.Icon
		if dev.Connected {
			statusIcon = ""
		}

		battery := ""
		if dev.Battery >= 0 {
			battery = fmt.Sprintf("%d%%", dev.Battery)
		}

		rows = append(rows, table.Row{
			statusIcon,
			dev.Name,
			dev.MAC,
			battery,
		})
	}

	m.Table.SetRows(rows)

	if m.Table.Cursor() >= len(rows) && len(rows) > 0 {
		m.Table.GotoTop()
		m.Cursor = m.Table.Cursor()
	}
}
