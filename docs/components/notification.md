# Notification / Notifications

Toasts.

Source: `component/notification.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#notification--notifications--toasts) · Example: [`component/form_notification_test.go`](../../component/form_notification_test.go)

## Usage

```go
func TestNotificationsBuildAndClear(t *testing.T) {
	ns := kit.NewNotifications().Placement("top-right")
```

## Features and API

- `NewNotification(title string) *Notification` — `Message(s)`, `Variant(AlertVariant)`, `Icon(name)`, `Duration(ms)`, `OnClose(func(w))`, `Action(label, f)`
- `NewNotifications() *Notifications` — `Add(n)`, `Remove(n)`, `Count()`, `OnExpiry(f)`; embed the stack once near the window root.
