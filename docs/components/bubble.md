# Bubble

Chat bubble.

Source: `component/bubble.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#bubble--chat-bubble)

## Usage

```go
component.NewBubble("Hello there").
	Variant(component.BubbleUser).
	Author("Ada").
	Timestamp("10:24")
```
## Features and API

- `type BubbleVariant int` — `BubbleUser` (right, primary fill), `BubbleAssistant` (left, muted), `BubbleSystem` (centered)
- `NewBubble(text string) *Bubble`
- Setters: `Variant`, `Author(string)`, `Timestamp(string)`, `MaxWidth(w)`, `Color(c)`
