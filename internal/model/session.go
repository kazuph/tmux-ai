package model

// Session represents a tmux session
type Session struct {
	ID       string   // e.g., $0, $1
	Name     string   // Session name
	Attached bool     // Whether this session is attached
	Windows  []Window // Windows in this session
}
