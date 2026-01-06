package tui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kazuph/tmux-ai/internal/model"
	"github.com/kazuph/tmux-ai/internal/tmux"
)

// PaneStatus represents the activity status of a pane
type PaneStatus int

const (
	StatusUnknown PaneStatus = iota
	StatusActive             // Content changed since last refresh
	StatusIdle               // No change, but not at prompt
	StatusReady              // At prompt, waiting for input
)

// PaneInfo holds pane data with preview
type PaneInfo struct {
	Pane        model.Pane
	Preview     []string   // Captured pane content (from bottom)
	PreviewHash string     // Hash for change detection
	Status      PaneStatus // Activity status
}

// Model represents the application state
type Model struct {
	panes      []PaneInfo
	prevHashes map[string]string // Previous hashes for change detection (key: pane ID)
	cursor     int               // Current selected pane index
	cols       int               // Number of columns in grid
	width      int
	height     int
	styles     Styles
	keymap     KeyMap
	client     *tmux.Client
	loading    bool
	err        error
	quitting   bool
}

// Messages
type tmuxDataMsg struct {
	panes []PaneInfo
}

type errMsg struct {
	err error
}

type tickMsg time.Time

// NewModel creates a new model
func NewModel() Model {
	return Model{
		styles:     DefaultStyles(),
		keymap:     DefaultKeyMap(),
		client:     tmux.NewClient(),
		loading:    true,
		cols:       3, // Default 3 columns
		prevHashes: make(map[string]string),
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadTmuxData, tickCmd())
}

// tickCmd returns a command that triggers a refresh every 10 seconds
func tickCmd() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) loadTmuxData() tea.Msg {
	sessions, err := m.client.GetAllData()
	if err != nil {
		return errMsg{err: err}
	}

	// Flatten all panes and capture their content
	var panes []PaneInfo
	for _, session := range sessions {
		for _, window := range session.Windows {
			for _, pane := range window.Panes {
				preview := capturePane(pane.SessionName, pane.WindowIndex, pane.Index)
				hash := computeHash(preview)
				panes = append(panes, PaneInfo{
					Pane:        pane,
					Preview:     preview,
					PreviewHash: hash,
				})
			}
		}
	}

	return tmuxDataMsg{panes: panes}
}

// computeHash creates a simple hash of preview content
func computeHash(lines []string) string {
	return strings.Join(lines, "\n")
}

// detectStatus determines the status of a pane based on content
func detectStatus(preview []string, changed bool) PaneStatus {
	if len(preview) == 0 {
		return StatusUnknown
	}

	// Get the last non-empty line (most important for detection)
	var lastLine string
	for i := len(preview) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(preview[i])
		if trimmed != "" {
			lastLine = trimmed
			break
		}
	}

	if lastLine == "" {
		return StatusUnknown
	}

	// 1. First check for READY state (shell prompt waiting for input)
	// Shell prompts typically end with these characters
	promptEndings := []string{"$ ", "% ", "# ", "> ", "❯ ", "➜ ", "→ "}
	for _, ending := range promptEndings {
		if strings.HasSuffix(lastLine+" ", ending) {
			return StatusReady
		}
	}
	// Also check if line IS just a prompt character
	singlePrompts := []string{"$", "%", "#", ">", "❯", "➜", "→"}
	for _, p := range singlePrompts {
		if lastLine == p || strings.HasSuffix(lastLine, " "+p) {
			return StatusReady
		}
	}

	// Check for Claude Code input state (waiting for input)
	// Claude Code shows ">" at start when waiting for input
	if strings.HasPrefix(lastLine, "> ") && len(lastLine) < 10 {
		return StatusReady
	}
	// Or just separator line means ready
	if strings.HasPrefix(lastLine, "───") || strings.HasPrefix(lastLine, "━━━") {
		return StatusReady
	}

	// 2. Check for ACTIVE state (something is running)
	// Join last 3 lines for pattern matching
	var recentContent string
	count := 0
	for i := len(preview) - 1; i >= 0 && count < 3; i-- {
		trimmed := strings.TrimSpace(preview[i])
		if trimmed != "" {
			recentContent = trimmed + " " + recentContent
			count++
		}
	}

	// Active indicators - processes running
	activePatterns := []string{
		"Crafting", "Thinking", "Working", "Loading", "Building",
		"Compiling", "Installing", "Downloading", "Fetching",
		"✻", "⏺", "⏵", "●", "◐", "◑", "◒", "◓", // Spinners
		"(esc to interrupt", "(y/n)", "[Y/n]", "[y/N]", // Prompts
		"...", "…", // Progress indicators
		"[=", "[#", // Progress bars
	}

	for _, pattern := range activePatterns {
		if strings.Contains(recentContent, pattern) {
			return StatusActive
		}
	}

	// 3. If content changed recently, it's active
	if changed {
		return StatusActive
	}

	// 4. Otherwise it's idle (no prompt, no activity, no changes)
	return StatusIdle
}

// capturePane captures the content of a pane (from bottom)
func capturePane(sessionName string, windowIndex, paneIndex int) []string {
	target := fmt.Sprintf("%s:%d.%d", sessionName, windowIndex, paneIndex)
	cmd := exec.Command("tmux", "capture-pane", "-t", target, "-p", "-J")
	out, err := cmd.Output()
	if err != nil {
		return []string{"(capture failed)"}
	}

	lines := strings.Split(string(out), "\n")

	// Remove trailing empty lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	// Take from bottom (last N lines) to show most recent output
	maxLines := 50
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}

	return lines
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Adjust columns based on width
		m.cols = m.calculateCols()
		return m, nil

	case tmuxDataMsg:
		// Detect status by comparing with previous hashes
		for i := range msg.panes {
			paneID := msg.panes[i].Pane.ID
			prevHash, exists := m.prevHashes[paneID]
			changed := !exists || prevHash != msg.panes[i].PreviewHash
			msg.panes[i].Status = detectStatus(msg.panes[i].Preview, changed)
			// Update hash for next comparison
			m.prevHashes[paneID] = msg.panes[i].PreviewHash
		}
		m.panes = msg.panes
		m.loading = false
		return m, nil

	case errMsg:
		m.err = msg.err
		m.loading = false
		return m, nil

	case tickMsg:
		// Auto refresh every 10 seconds
		return m, tea.Batch(m.loadTmuxData, tickCmd())
	}

	return m, nil
}

func (m Model) calculateCols() int {
	if m.width < 80 {
		return 1
	} else if m.width < 160 {
		return 2
	} else if m.width < 240 {
		return 3
	}
	return 4
}

func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.loading {
		return m, nil
	}

	switch {
	case key.Matches(msg, m.keymap.Quit):
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, m.keymap.Left):
		// Move left in grid
		if m.cursor%m.cols > 0 {
			m.cursor--
		}
		return m, nil

	case key.Matches(msg, m.keymap.Right):
		// Move right in grid
		if m.cursor%m.cols < m.cols-1 && m.cursor+1 < len(m.panes) {
			m.cursor++
		}
		return m, nil

	case key.Matches(msg, m.keymap.Up):
		// Move up in grid
		if m.cursor-m.cols >= 0 {
			m.cursor -= m.cols
		}
		return m, nil

	case key.Matches(msg, m.keymap.Down):
		// Move down in grid
		if m.cursor+m.cols < len(m.panes) {
			m.cursor += m.cols
		}
		return m, nil

	case key.Matches(msg, m.keymap.Select):
		return m.selectPane()

	case key.Matches(msg, m.keymap.Refresh):
		m.loading = true
		return m, m.loadTmuxData
	}

	return m, nil
}

func (m Model) selectPane() (Model, tea.Cmd) {
	if len(m.panes) == 0 || m.cursor >= len(m.panes) {
		return m, nil
	}

	pane := m.panes[m.cursor].Pane
	err := m.client.SelectPane(pane.SessionName, pane.WindowIndex, pane.Index)
	if err != nil {
		m.err = err
		return m, nil
	}

	// Don't quit - keep TUI open so user can switch between panes
	// User must explicitly quit with Esc/q/Ctrl+C
	return m, nil
}

// View renders the UI
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	if m.loading {
		return "\n  Loading tmux panes...\n"
	}

	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n\n  Press 'q' to quit.\n", m.err)
	}

	if len(m.panes) == 0 {
		return "\n  No tmux panes found.\n"
	}

	var b strings.Builder

	// Compact header (1 line)
	header := m.styles.Header.Render("tmux-ai")
	subtitle := m.styles.Dim.Render(fmt.Sprintf(" %d panes", len(m.panes)))
	b.WriteString(header + subtitle + "\n")

	// Calculate grid dimensions
	rows := (len(m.panes) + m.cols - 1) / m.cols

	// Calculate tile dimensions - use maximum available space
	// -2 for header line and help line
	availableHeight := m.height - 2
	if availableHeight < 4 {
		availableHeight = 4
	}

	tileWidth := m.width / m.cols
	if tileWidth < 20 {
		tileWidth = 20
	}

	tileHeight := availableHeight / rows
	if tileHeight < 4 {
		tileHeight = 4
	}

	// Render grid
	for row := 0; row < rows; row++ {
		var tiles []string
		for col := 0; col < m.cols; col++ {
			idx := row*m.cols + col
			if idx < len(m.panes) {
				tiles = append(tiles, m.renderTile(idx, tileWidth, tileHeight))
			}
		}
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, tiles...))
		if row < rows-1 {
			b.WriteString("\n")
		}
	}

	// Compact help (same line if space permits)
	b.WriteString("\n" + m.renderHelp())

	return b.String()
}

func (m Model) renderTile(idx int, width, height int) string {
	paneInfo := m.panes[idx]
	pane := paneInfo.Pane
	isSelected := idx == m.cursor

	// Ensure minimum dimensions
	if width < 20 {
		width = 20
	}
	if height < 4 {
		height = 4
	}

	// Status indicator with color
	var statusIcon string
	var statusColor lipgloss.Color
	switch paneInfo.Status {
	case StatusActive:
		statusIcon = "●"
		statusColor = lipgloss.Color("202") // Orange - running
	case StatusIdle:
		statusIcon = "○"
		statusColor = lipgloss.Color("240") // Gray - idle
	case StatusReady:
		statusIcon = "●"
		statusColor = lipgloss.Color("46") // Green - ready
	default:
		statusIcon = "?"
		statusColor = lipgloss.Color("245")
	}

	// Pane title or command
	var paneTitle string
	if pane.Title != "" && pane.Title != pane.Command {
		paneTitle = pane.Title
	} else {
		paneTitle = pane.Command
	}

	// Border style
	var borderStyle lipgloss.Border
	var borderColor lipgloss.Color
	if isSelected {
		borderStyle = lipgloss.RoundedBorder()
		borderColor = lipgloss.Color("51") // Cyan for selected
	} else {
		borderStyle = lipgloss.RoundedBorder()
		borderColor = lipgloss.Color("238") // Dark gray
	}

	// Calculate content area (width minus border)
	contentWidth := width - 4
	if contentWidth < 10 {
		contentWidth = 10
	}

	// Title line: statusIcon WindowName:loc command
	loc := fmt.Sprintf("%d.%d", pane.WindowIndex, pane.Index)
	winName := truncate(pane.WindowName, 15)
	titleLen := contentWidth - len(winName) - len(loc) - 6
	if titleLen < 5 {
		titleLen = 5
	}

	titleLine := fmt.Sprintf("%s %s:%s %s",
		lipgloss.NewStyle().Foreground(statusColor).Render(statusIcon),
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81")).Render(winName),
		lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Render(loc),
		lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(truncate(paneTitle, titleLen)))

	// Preview content - height minus title line and borders
	contentHeight := height - 3
	if contentHeight < 1 {
		contentHeight = 1
	}

	var previewLines []string
	startIdx := 0
	if len(paneInfo.Preview) > contentHeight {
		startIdx = len(paneInfo.Preview) - contentHeight
	}

	for i := startIdx; i < len(paneInfo.Preview); i++ {
		line := paneInfo.Preview[i]
		// Truncate long lines
		if len(line) > contentWidth {
			line = line[:contentWidth-1] + "…"
		}
		// Use bright white for content
		previewLines = append(previewLines, lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Render(line))
	}

	// Pad to fill height
	for len(previewLines) < contentHeight {
		previewLines = append(previewLines, "")
	}

	content := titleLine + "\n" + strings.Join(previewLines, "\n")

	tileStyle := lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(borderColor).
		Width(contentWidth).
		Height(height - 2)

	return tileStyle.Render(content)
}

func (m Model) renderHelp() string {
	help := m.styles.HelpKey.Render("hjkl") + m.styles.HelpDesc.Render(":nav ") +
		m.styles.HelpKey.Render("⏎") + m.styles.HelpDesc.Render(":sel ") +
		m.styles.HelpKey.Render("r") + m.styles.HelpDesc.Render(":ref ") +
		m.styles.HelpKey.Render("q") + m.styles.HelpDesc.Render(":quit ") +
		m.styles.Dim.Render("●") + m.styles.Dim.Render("=") +
		lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Render("ready") + " " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("202")).Render("run") + " " +
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("idle")
	return help
}

// truncate shortens a string to maxLen
func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen < 4 {
		if maxLen <= len(s) {
			return s[:maxLen]
		}
		return s
	}
	return s[:maxLen-3] + "..."
}
