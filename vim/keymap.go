package vim

import (
	"github.com/charmbracelet/bubbles/key"
)

type KeyMap struct {
	Up         key.Binding
	Down       key.Binding
	Left       key.Binding
	Right      key.Binding
	Insert     key.Binding
	Append     key.Binding
	AppendEnd  key.Binding
	Normal     key.Binding
	Quit       key.Binding
	DeleteChar key.Binding
	DeleteLine key.Binding
	Yank       key.Binding
	Paste      key.Binding
	Toggle     key.Binding
	AddAbove   key.Binding
	AddBelow   key.Binding
	LineStart  key.Binding
	LineEnd    key.Binding
	WordStart  key.Binding
	WordEnd    key.Binding
	DeleteWord key.Binding
	GoToFirst  key.Binding
	GoToLast   key.Binding
	Help       key.Binding
}

var DefaultKeyMap = KeyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("↓/j", "move down"),
	),
	Left: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("←/h", "move left"),
	),
	Right: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("→/l", "move right"),
	),
	Insert: key.NewBinding(
		key.WithKeys("i"),
		key.WithHelp("i", "insert mode"),
	),
	Append: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "append after cursor"),
	),
	AppendEnd: key.NewBinding(
		key.WithKeys("A"),
		key.WithHelp("A", "append to end"),
	),
	Normal: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "normal mode"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
	DeleteChar: key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "delete char"),
	),
	DeleteLine: key.NewBinding(
		key.WithKeys("d", "d"),
		key.WithHelp("dd", "delete task"),
	),
	Yank: key.NewBinding(
		key.WithKeys("y", "y"),
		key.WithHelp("yy", "copy task"),
	),
	Paste: key.NewBinding(
		key.WithKeys("p"),
		key.WithHelp("p", "paste"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("enter", " "),
		key.WithHelp("enter", "toggle complete"),
	),
	AddAbove: key.NewBinding(
		key.WithKeys("O"),
		key.WithHelp("O", "add above"),
	),
	AddBelow: key.NewBinding(
		key.WithKeys("o"),
		key.WithHelp("o", "add below"),
	),
	LineStart: key.NewBinding(
		key.WithKeys("0"),
		key.WithHelp("0", "line start"),
	),
	LineEnd: key.NewBinding(
		key.WithKeys("$"),
		key.WithHelp("$", "line end"),
	),
	WordStart: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "word start"),
	),
	WordEnd: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "word end"),
	),
	DeleteWord: key.NewBinding(
		key.WithKeys("d", "w"),
		key.WithHelp("dw", "delete word"),
	),
	GoToFirst: key.NewBinding(
		key.WithKeys("g", "g"),
		key.WithHelp("gg", "first task"),
	),
	GoToLast: key.NewBinding(
		key.WithKeys("G"),
		key.WithHelp("G", "last task"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}
