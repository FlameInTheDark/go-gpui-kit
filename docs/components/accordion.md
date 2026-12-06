# Accordion

Stack of collapsible items.

Source: `component/accordion.go` · single-open by default, optional multi-open.` · Full API: [COMPONENTS.md](../COMPONENTS.md#accordion--stack-of-collapsible-items) · Example: [`examples/dock/main.go`](../../examples/dock/main.go)

## Usage

```go
return storyPage(w, "Accordion", "Collapsible sections, one open at a time.",
	component.NewAccordion(
		component.AccordionItem{ID: "one", Title: "First section", Content: component.NewLabel("The first section body.")},
		component.AccordionItem{ID: "two", Title: "Second section", Content: component.NewLabel("The second section body.")},
		component.AccordionItem{ID: "three", Title: "Third section", Content: component.NewLabel("The third section body.")},
	).OpenID("one"))
```

## Features and API

- `type AccordionItem struct { ID string; Title string; Content gpui.Element; Disabled bool }`
- `NewAccordion(items ...AccordionItem) *Accordion`
- Setters: `OpenID(id)`, `MultiOpen()`, `OnToggle(func(id string, open bool, w))`, `Size(Size)`, `Bordered()`

```go
faq := component.NewAccordion(
        component.AccordionItem{ID: "what", Title: "What is it?", Content: elements.NewText("…")},
        component.AccordionItem{ID: "why", Title: "Why fluent setters?", Content: elements.NewText("…")},
).OpenID("what").Bordered()
```
