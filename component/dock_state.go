package component

import (
	"encoding/json"
	"fmt"
)

// Persisted container names. These are part of the on-disk schema and must
// never change.
const (
	stackPanelName = "StackPanel"
	tabPanelName   = "TabPanel"
)

// PanelInfoKind is the discriminator of a persisted panel entry.
type PanelInfoKind string

const (
	// PanelInfoStack is a split container.
	PanelInfoStack PanelInfoKind = "stack"
	// PanelInfoTabs is a tab group.
	PanelInfoTabs PanelInfoKind = "tabs"
	// PanelInfoPanel is a leaf panel with host-defined JSON payload.
	PanelInfoPanel PanelInfoKind = "panel"
)

// PanelInfo describes one persisted container.
type PanelInfo struct {
	Kind        PanelInfoKind
	Sizes       []float32
	Axis        int
	ActiveIndex int
	Payload     json.RawMessage
}

// StackInfo builds split panel info.
func StackInfo(sizes []float32, axis Axis) PanelInfo {
	ax := 0
	if axis == Vertical {
		ax = 1
	}
	return PanelInfo{Kind: PanelInfoStack, Sizes: append([]float32(nil), sizes...), Axis: ax}
}

// TabsInfo builds tab group panel info.
func TabsInfo(activeIndex int) PanelInfo {
	return PanelInfo{Kind: PanelInfoTabs, ActiveIndex: activeIndex}
}

// LeafInfo builds leaf panel info carrying host JSON.
func LeafInfo(payload json.RawMessage) PanelInfo {
	return PanelInfo{Kind: PanelInfoPanel, Payload: payload}
}

// MarshalJSON writes the schema-tagged form:
//
//	{"stack":{"sizes":[...],"axis":0}}
//	{"tabs":{"active_index":0}}
//	{"panel":<host json>}
func (i PanelInfo) MarshalJSON() ([]byte, error) {
	switch i.Kind {
	case PanelInfoStack:
		sizes := i.Sizes
		if sizes == nil {
			sizes = []float32{}
		}
		return json.Marshal(map[string]any{
			"stack": map[string]any{"sizes": sizes, "axis": i.Axis},
		})
	case PanelInfoTabs:
		return json.Marshal(map[string]any{
			"tabs": map[string]any{"active_index": i.ActiveIndex},
		})
	default:
		payload := i.Payload
		if len(payload) == 0 {
			payload = json.RawMessage("null")
		}
		return json.Marshal(map[string]any{"panel": payload})
	}
}

// UnmarshalJSON reads any of the three schema forms.
func (i *PanelInfo) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if stack, ok := raw["stack"]; ok {
		var body struct {
			Sizes []float32 `json:"sizes"`
			Axis  int       `json:"axis"`
		}
		if err := json.Unmarshal(stack, &body); err != nil {
			return err
		}
		i.Kind = PanelInfoStack
		i.Sizes = body.Sizes
		i.Axis = body.Axis
		return nil
	}
	if tabs, ok := raw["tabs"]; ok {
		var body struct {
			ActiveIndex int `json:"active_index"`
		}
		if err := json.Unmarshal(tabs, &body); err != nil {
			return err
		}
		i.Kind = PanelInfoTabs
		i.ActiveIndex = body.ActiveIndex
		return nil
	}
	if panel, ok := raw["panel"]; ok {
		i.Kind = PanelInfoPanel
		i.Payload = append(json.RawMessage(nil), panel...)
		return nil
	}
	return fmt.Errorf("dock: unknown panel info %s", string(data))
}

// PanelState is one persisted container. Leaves carry a host payload.
type PanelState struct {
	PanelName string       `json:"panel_name"`
	Children  []PanelState `json:"children"`
	Info      PanelInfo    `json:"info"`
}

// NewPanelState creates a named leaf state.
func NewPanelState(name string) PanelState {
	return PanelState{PanelName: name, Children: []PanelState{}, Info: LeafInfo(nil)}
}

// DockState is the persisted state of one dock.
type DockState struct {
	Panel     PanelState `json:"panel"`
	Placement string     `json:"placement"`
	Size      float32    `json:"size"`
	Open      bool       `json:"open"`
}

// DockAreaState is the persisted state of a whole dock area.
type DockAreaState struct {
	Version    *int       `json:"version,omitempty"`
	Center     PanelState `json:"center"`
	LeftDock   *DockState `json:"left_dock,omitempty"`
	RightDock  *DockState `json:"right_dock,omitempty"`
	BottomDock *DockState `json:"bottom_dock,omitempty"`
}

// DockPlacement names a region.
const (
	DockCenter = "center"
	DockLeft   = "left"
	DockBottom = "bottom"
	DockRight  = "right"
)

// dumpPanelState converts a pane node to its persisted form. The source
// callback supplies the leaf state for a panel id.
func dumpPanelState(n *PaneNode, source func(PanelID) PanelState) PanelState {
	if n == nil {
		return PanelState{}
	}
	if n.Kind == PaneSplit {
		sizes := make([]float32, len(n.Sizes))
		copy(sizes, n.Sizes)
		children := make([]PanelState, 0, len(n.Children))
		for _, c := range n.Children {
			children = append(children, dumpPanelState(c, source))
		}
		return PanelState{PanelName: stackPanelName, Children: children, Info: StackInfo(sizes, n.Axis)}
	}
	children := make([]PanelState, 0, len(n.Panels))
	for _, p := range n.Panels {
		children = append(children, source(p))
	}
	return PanelState{PanelName: tabPanelName, Children: children, Info: TabsInfo(n.ActiveIx)}
}

// buildPanelTree converts a persisted tree to a live pane tree. The builder
// returns the live panel id for a leaf, or 0 to drop it.
func buildPanelTree(state PanelState, rootKind RootKind, builder func(PanelState, PanelInfo) PanelID) *PaneTree {
	tree := &PaneTree{RootKind: rootKind}
	var build func(PanelState) *PaneNode
	build = func(s PanelState) *PaneNode {
		id := newDockNodeID()
		switch s.Info.Kind {
		case PanelInfoStack:
			children := make([]*PaneNode, 0, len(s.Children))
			for _, child := range s.Children {
				if c := build(child); c != nil {
					children = append(children, c)
				}
			}
			sizes := make([]float32, len(children))
			for i := range children {
				if i < len(s.Info.Sizes) && s.Info.Sizes[i] > 0 {
					sizes[i] = s.Info.Sizes[i]
				}
			}
			axis := Horizontal
			if s.Info.Axis != 0 {
				axis = Vertical
			}
			return &PaneNode{ID: id, Kind: PaneSplit, Axis: axis, Children: children, Sizes: sizes}
		case PanelInfoTabs:
			panels := collectTabPanels(s.Children, builder)
			return &PaneNode{ID: id, Kind: PaneTabs, Panels: panels, ActiveIx: s.Info.ActiveIndex}
		case PanelInfoPanel:
			if s.PanelName == stackPanelName {
				return &PaneNode{ID: id, Kind: PaneSplit, Axis: Horizontal}
			}
			panels := []PanelID{}
			if s.PanelName != tabPanelName {
				if p := builder(s, s.Info); p != 0 {
					panels = append(panels, p)
				}
			}
			return &PaneNode{ID: id, Kind: PaneTabs, Panels: panels}
		default:
			return &PaneNode{ID: id, Kind: PaneTabs}
		}
	}
	root := build(state)
	if root == nil {
		root = &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: Horizontal}
	}
	if rootKind == RootKindSplit && root.Kind != PaneSplit {
		root = &PaneNode{
			ID: newDockNodeID(), Kind: PaneSplit, Axis: Horizontal,
			Children: []*PaneNode{root}, Sizes: []float32{0},
		}
	}
	tree.Root = root
	tree.Normalize()
	return tree
}

// collectTabPanels flattens nested tab groups and drops defective container
// placeholders.
func collectTabPanels(states []PanelState, builder func(PanelState, PanelInfo) PanelID) []PanelID {
	var out []PanelID
	for _, child := range states {
		switch child.Info.Kind {
		case PanelInfoTabs:
			out = append(out, collectTabPanels(child.Children, builder)...)
		case PanelInfoPanel:
			if child.PanelName == tabPanelName || child.PanelName == stackPanelName {
				continue
			}
			if p := builder(child, child.Info); p != 0 {
				out = append(out, p)
			}
		default:
			if p := builder(child, child.Info); p != 0 {
				out = append(out, p)
			}
		}
	}
	return out
}
