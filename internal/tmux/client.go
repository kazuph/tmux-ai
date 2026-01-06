package tmux

import (
	"os/exec"
	"strconv"
	"strings"

	"github.com/kazuph/tmux-ai/internal/model"
)

// Client provides methods to interact with tmux
type Client struct{}

// NewClient creates a new tmux client
func NewClient() *Client {
	return &Client{}
}

// GetAllData retrieves all sessions, windows, and panes
func (c *Client) GetAllData() ([]model.Session, error) {
	sessions, err := c.listSessions()
	if err != nil {
		return nil, err
	}

	windows, err := c.listWindows()
	if err != nil {
		return nil, err
	}

	panes, err := c.listPanes()
	if err != nil {
		return nil, err
	}

	// Build the hierarchy
	return c.buildHierarchy(sessions, windows, panes), nil
}

// SelectPane switches focus to the specified pane
func (c *Client) SelectPane(sessionName string, windowIndex int, paneIndex int) error {
	target := sessionName + ":" + strconv.Itoa(windowIndex) + "." + strconv.Itoa(paneIndex)
	cmd := exec.Command("tmux", "select-window", "-t", sessionName+":"+strconv.Itoa(windowIndex))
	if err := cmd.Run(); err != nil {
		return err
	}
	cmd = exec.Command("tmux", "select-pane", "-t", target)
	return cmd.Run()
}

// SelectWindow switches focus to the specified window
func (c *Client) SelectWindow(sessionName string, windowIndex int) error {
	target := sessionName + ":" + strconv.Itoa(windowIndex)
	cmd := exec.Command("tmux", "select-window", "-t", target)
	return cmd.Run()
}

func (c *Client) listSessions() ([]model.Session, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_id}:#{session_name}:#{session_attached}")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseSessions(string(out))
}

func (c *Client) listWindows() ([]model.Window, error) {
	cmd := exec.Command("tmux", "list-windows", "-a", "-F", "#{session_name}:#{window_id}:#{window_index}:#{window_name}:#{window_active}")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseWindows(string(out))
}

func (c *Client) listPanes() ([]model.Pane, error) {
	cmd := exec.Command("tmux", "list-panes", "-a", "-F", "#{session_name}:#{window_index}:#{window_name}:#{pane_index}:#{pane_id}:#{pane_active}:#{pane_current_path}:#{pane_current_command}:#{pane_title}:#{pane_width}x#{pane_height}")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parsePanes(string(out))
}

func (c *Client) buildHierarchy(sessions []model.Session, windows []model.Window, panes []model.Pane) []model.Session {
	// Map panes to windows
	windowPanes := make(map[string][]model.Pane)
	for _, p := range panes {
		key := p.SessionName + ":" + strconv.Itoa(p.WindowIndex)
		windowPanes[key] = append(windowPanes[key], p)
	}

	// Assign panes to windows
	for i := range windows {
		key := windows[i].SessionName + ":" + strconv.Itoa(windows[i].Index)
		windows[i].Panes = windowPanes[key]
	}

	// Map windows to sessions
	sessionWindows := make(map[string][]model.Window)
	for _, w := range windows {
		sessionWindows[w.SessionName] = append(sessionWindows[w.SessionName], w)
	}

	// Assign windows to sessions
	for i := range sessions {
		sessions[i].Windows = sessionWindows[sessions[i].Name]
	}

	return sessions
}

func parseSessions(output string) ([]model.Session, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	sessions := make([]model.Session, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 3 {
			continue
		}
		sessions = append(sessions, model.Session{
			ID:       parts[0],
			Name:     parts[1],
			Attached: parts[2] == "1",
		})
	}
	return sessions, nil
}

func parseWindows(output string) ([]model.Window, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	windows := make([]model.Window, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 5 {
			continue
		}
		idx, _ := strconv.Atoi(parts[2])
		windows = append(windows, model.Window{
			SessionName: parts[0],
			ID:          parts[1],
			Index:       idx,
			Name:        parts[3],
			Active:      parts[4] == "1",
		})
	}
	return windows, nil
}

func parsePanes(output string) ([]model.Pane, error) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	panes := make([]model.Pane, 0, len(lines))

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 10 {
			continue
		}
		windowIdx, _ := strconv.Atoi(parts[1])
		paneIdx, _ := strconv.Atoi(parts[3])

		// Parse size (e.g., "102x58")
		size := parts[9]
		sizeParts := strings.Split(size, "x")
		width, height := 0, 0
		if len(sizeParts) == 2 {
			width, _ = strconv.Atoi(sizeParts[0])
			height, _ = strconv.Atoi(sizeParts[1])
		}

		panes = append(panes, model.Pane{
			SessionName: parts[0],
			WindowIndex: windowIdx,
			WindowName:  parts[2],
			Index:       paneIdx,
			ID:          parts[4],
			Active:      parts[5] == "1",
			CurrentPath: parts[6],
			Command:     parts[7],
			Title:       parts[8],
			Width:       width,
			Height:      height,
		})
	}
	return panes, nil
}
