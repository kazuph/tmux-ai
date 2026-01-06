package model

// Pane represents a tmux pane
type Pane struct {
	ID          string // e.g., %408, %409
	Index       int    // Pane index
	Active      bool   // Whether this pane is active
	CurrentPath string // Current working directory
	Command     string // Currently running command
	Width       int    // Pane width
	Height      int    // Pane height
	SessionName string // Parent session name
	WindowIndex int    // Parent window index
	WindowName  string // Parent window name
	Title       string // Pane title (status line)
}
