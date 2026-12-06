// Command syntect shows the same snippets highlighted in several languages,
// using the kit's built-in code block renderer.
package main

import (
	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type sample struct {
	Label string
	Lang  string
	Code  string
}

var samples = []sample{
	{
		Label: "Rust",
		Lang:  "rust",
		Code: `/// A point in two dimensions.
#[derive(Debug, Clone, Copy)]
pub struct Point {
    x: f32,
    y: f32,
}

impl Point {
    pub fn distance(&self, other: &Point) -> f32 {
        let (dx, dy) = (self.x - other.x, self.y - other.y);
        (dx * dx + dy * dy).sqrt()
    }
}

fn main() {
    let origin = Point { x: 0.0, y: 0.0 };
    println!("{:?} is {} away", origin, origin.distance(&Point { x: 3.0, y: 4.0 }));
}
`,
	},
	{
		Label: "TOML",
		Lang:  "toml",
		Code: `[package]
name = "demo"
version = "0.1.0" # bumped on release
edition = "2024"

[dependencies]
serde = { version = "1", features = ["derive"] }

[[bin]]
name = "demo"
path = "src/main.rs"
`,
	},
	{
		Label: "TypeScript",
		Lang:  "typescript",
		Code: `interface User {
  id: number;
  name: string;
  email?: string;
}

export async function load(id: number): Promise<User> {
  const response = await fetch(` + "`/api/users/${id}`" + `);
  if (!response.ok) throw new Error(` + "`HTTP ${response.status}`" + `);
  return (await response.json()) as User;
}
`,
	},
	{
		Label: "Python",
		Lang:  "python",
		Code: `from dataclasses import dataclass


@dataclass
class Order:
    """One line of an order."""
    sku: str
    quantity: int = 1

    def total(self, price: float) -> float:
        return self.quantity * price  # no discounts yet
`,
	},
}

type example struct {
	tabs *component.Tabs
}

func main() {
	e := &example{}
	tabs := make([]component.Tab, 0, len(samples))
	for _, s := range samples {
		tabs = append(tabs, component.Tab{ID: s.Label, Label: s.Label})
	}
	e.tabs = component.NewTabs(tabs).Variant(component.TabsPills).
		OnChange(func(_ string, w *gpui.Window) { w.Refresh() })

	demo.Run("Syntax highlighting", 960, 760, func(w *gpui.Window) gpui.Element {
		var active sample
		for _, s := range samples {
			if s.Label == e.tabs.Active() {
				active = s
			}
		}
		block := component.NewCodeBlock(active.Code).Language(active.Lang).Width(880)

		page := elements.NewDiv().FlexCol().Size_Full().P_5().Gap_4()
		page.Child(component.NewLabel("Syntax highlighting").SemiBold().Size(component.SizeXl))
		page.Child(component.NewLabel("Each sample is highlighted by the same tokenizer and theme used by the code block component.").Muted())
		page.Child(e.tabs)
		page.Child(component.NewScrollable(
			elements.NewDiv().W(demo.Len(900)).Child(block),
		).Vertical().Height(520))
		return demo.WindowPage(w, page)
	})
}
