package model

// Window represents a tmux window
type Window struct {
	ID          string // e.g., @91, @92
	Index       int    // Window index
	Name        string // Window name
	Active      bool   // Whether this window is active
	SessionName string // Parent session name
	Panes       []Pane // Panes in this window
}
