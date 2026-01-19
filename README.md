# Todo TUI with VIM Motions

A terminal-based todo list application built with Go and Bubbletea, featuring VIM-style keybindings for efficient task management.

## Features

- ✅ **VIM Navigation**: `j/k` to move up/down through tasks
- ✅ **VIM Editing**: `i` for insert mode, `a` to append, standard VIM motions
- ✅ **Task Management**: Add, delete, toggle completion
- ✅ **VIM Motions**: `h/l` for cursor movement, `0/$` for line boundaries, `w/b` for words
- ✅ **Yank/Paste**: `yy` to copy, `p` to paste tasks
- ✅ **Persistent Storage**: Auto-saves to `~/.todo-tui.json`
- ✅ **Help System**: Press `?` to see all keybindings
- ✅ **Mode Indicator**: Shows current VIM mode (NORMAL/INSERT)

## Installation

```bash
# Clone or download the repository
cd todo-tui

# Build the application
go build -o todo-tui .

# Run
./todo-tui
```

## Keybindings

### Normal Mode

**Navigation**
- `j` / `↓` - Move down
- `k` / `↑` - Move up
- `gg` - Jump to first task
- `G` - Jump to last task

**Editing**
- `i` - Enter insert mode at cursor position
- `a` - Append after cursor
- `A` - Append to end of line
- `o` - Add new task below
- `O` - Add new task above

**Text Operations**
- `h` / `←` - Move cursor left
- `l` / `→` - Move cursor right
- `0` - Move to start of line
- `$` - Move to end of line
- `b` - Move to previous word start
- `e` - Move to next word end
- `x` - Delete character at cursor
- `dd` - Delete current task
- `dw` - Delete word at cursor

**Yank/Paste**
- `yy` - Yank (copy) current task
- `p` - Paste yanked task below current

**Task Operations**
- `Enter` / `Space` - Toggle task completion
- `[ ]` - Task not completed
- `[✓]` - Task completed

### Insert Mode

- Type to add text
- `Backspace` - Delete character before cursor
- `Esc` - Return to normal mode

### Global Commands

- `q` - Quit application
- `?` - Show/hide help

## Usage

1. **Start the application**
   ```bash
   ./todo-tui
   ```

2. **Add a task**
   - Press `o` to add a new task below
   - Type your task description
   - Press `Esc` to save and exit insert mode

3. **Navigate tasks**
   - Use `j` and `k` to move through tasks

4. **Edit a task**
   - Navigate to the task
   - Press `i` to enter insert mode
   - Use `h/l` to position cursor
   - Type to add/edit text
   - Press `Esc` to save changes

5. **Mark task complete**
   - Navigate to the task
   - Press `Enter` or `Space`

6. **Delete a task**
   - Navigate to the task
   - Press `dd`

7. **Copy/paste tasks**
   - Navigate to task to copy
   - Press `yy` to yank
   - Navigate to destination
   - Press `p` to paste

## Data Storage

Tasks are automatically saved to `~/.todo-tui.json` after every operation.

The JSON format:
```json
[
  {
    "ID": "1234567890",
    "Text": "Complete the project",
    "Completed": false,
    "CreatedAt": "2024-01-19T10:00:00Z",
    "UpdatedAt": "2024-01-19T10:00:00Z"
  }
]
```

## Architecture

```
todo-tui/
├── main.go              # Entry point, Bubbletea model
├── models/              # Core data structures
│   ├── todo.go         # Todo item and VIM mode definitions
│   └── state.go        # Application state
├── ui/                  # UI components
│   ├── list.go         # Todo list rendering
│   └── styles.go      # Lipgloss styling
├── vim/                 # VIM system
│   ├── modes.go        # VIM command definitions
│   ├── keymap.go       # Key binding definitions
│   └── motions.go      # VIM motion handlers
└── storage/             # Persistence layer
    └── json.go         # JSON file storage
```

## Technical Details

- **Framework**: Bubbletea (Elm Architecture)
- **Styling**: Lipgloss
- **Keybindings**: Bubbles/key
- **Storage**: JSON file with atomic writes

## Development

```bash
# Run with hot reload (requires air or similar)
air

# Or manually
go run .

# Build for production
go build -o todo-tui .
```

## Contributing

Feel free to submit issues and enhancement requests!

## License

MIT
