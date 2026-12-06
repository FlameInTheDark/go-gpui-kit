# Dock

Dockable panel tree.

Source: `component/dock.go`, `dock_layout.go`, `dock_state.go`, `dock_render.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#dock--dockable-panel-tree) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
e.area = component.NewDockArea().Version(layoutVersion)
```

## Features and API

- `type DockArea` — a center region plus optional left, bottom and right docks,
  each a resizable tree of tab groups.
- `NewDockArea() *DockArea` — `Width`, `Height`, `Version`, `OnLayoutChanged`,
  `OnPanelRemoved`.
- Panels: `DockPanel{ID, Name, Title, Icon, Closable, Hidden, Content, OnActivate, OnDeactivate, Zoomable}`;
  `RegisterPanel(*DockPanel) PanelID`, `UnregisterPanel`, `Panel`, `Panels`.
- Regions: `Center`, `SetCenter`, `DockTree`, `SetDock`, `RemoveDock`,
  `SetDockSize`, `DockSize`, `IsDockOpen`, `IsDockCollapsible`,
  `SetDockCollapsible`, `IsDockLocked`, `SetDockLocked`, `ToggleDock`.
- Panels in regions: `AddPanel(panel, placement, w)`, `MovePanel`,
  `ClosePanel`, `CloseFocusedPanel`. Placement values are `DockCenter`,
  `DockLeft`, `DockBottom`, `DockRight`.
- Zoom: `ToggleZoom(node, w)`, `ToggleZoomActive(w)`, `ZoomedNode`,
  `FocusedNode`.
- Persistence: `Dump() DockAreaState`, `Load(DockAreaState) error`; the state
  types (`DockAreaState`, `DockState`, `PanelState`, `PanelInfo`) implement the
  persisted JSON schema.
- Layout algebra (`dock_layout.go`): `NodeID`, `PanelID`, `PaneNode`,
  `PaneTree`, `RootKind` (`RootKindSplit`, `RootKindAny`), `InsertTarget`,
  `TabsTarget`, `SplitTarget`, `Placement`; `InsertPanel`, `RemovePanel`,
  `MovePanel`, `Split`, `SetActive`, `SetSizes`, `AdoptSizes`, `Normalize`.
- Builder: `TabsLayout()`, `HSplit()`, `VSplit()` with `Panel(...)`,
  `Child(layout, size)`, `Build()` and `Tree(rootKind)`.
- Shortcuts: `shift-escape` toggles zoom; `ctrl-w` closes the focused group's
  displayed panel.
- Tab drags move a panel into another group or split it against an edge
  (left/right/top/bottom 35% zones); dropping on the strip past the last tab
  appends it. Overflowing tab strips pan with the mouse wheel. Split grips and
  dock grips resize.
