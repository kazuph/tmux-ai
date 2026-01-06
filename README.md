# tmux-ai

tmux pane viewer with grid layout. Navigate and switch between panes like watching multiple TV channels.

## Features

- Grid display of all tmux panes with live preview
- Status indicators: `●` Ready (green), `●` Running (orange), `○` Idle (gray)
- hjkl navigation
- Auto-refresh every 10 seconds
- Works with Claude Code, shell prompts, and running processes

## Installation

```bash
go install github.com/kazuph/tmux-ai/cmd/tmux-ai@latest
```

Or build from source:

```bash
git clone https://github.com/kazuph/tmux-ai.git
cd tmux-ai
make install
```

## Usage

Run inside a tmux session:

```bash
tmux-ai
```

### Keybindings

| Key | Action |
|-----|--------|
| `h/j/k/l` | Navigate grid |
| `Enter` | Focus selected pane |
| `r` | Manual refresh |
| `q/Esc` | Quit |

## Requirements

- Go 1.21+
- tmux

## License

MIT
