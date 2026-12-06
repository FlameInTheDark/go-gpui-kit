# Command

Command palette.

Source: `component/command.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#command--command-palette)

## Usage

```go
palette := component.NewCommand([]component.CommandItem{
	{ID: "open", Title: "Open file", Icon: "folder-open"},
	{ID: "save", Title: "Save", Icon: "save", Keywords: []string{"write"}},
}).Placeholder("Type a command")
palette.SetOpen(true)
```
## Features and API

- `type CommandItem struct { ID, Title, Description, Icon, Group string; Keywords []string; Disabled bool; OnSelect func(w) }`
- `NewCommand(items []CommandItem) *Command`
- Setters: `Open(bool)`/`IsOpen()`/`SetOpen(bool)`, `OnOpenChange`, `Placeholder`, `Width`, `Height`, `Query()`, `SetQuery`, `FilteredItems()`
- Keyboard navigation (arrows, enter, escape) is built in.
