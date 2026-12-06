# Message / MessageScroller

Chat rows.

Source: `component/message.go`, `message_scroller.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#message--messagescroller--chat-rows)

## Usage

```go
msg := component.NewMessage("Ship it!").Author("Ada").Timestamp("10:24")
scroller := component.NewMessageScroller().Follow(true)
scroller.Add(msg)
```
## Features and API

- `NewMessage(text string) *Message` — `Author`, `AvatarLabel`, `Timestamp`, `Reactions([]string)`, `OnReaction(func(emoji, w))`, `Edited()`, `Actions([]gpui.Element)`, `MaxWidth`
- `NewMessageScroller() *MessageScroller` — `Add(e)`, `Count()`, `AtBottom()`, `ScrollToBottom()`, `Follow(bool)`, `Reverse(bool)`, `Spacing`, `Padding`, `OnScroll`, `List() *elements.List`
