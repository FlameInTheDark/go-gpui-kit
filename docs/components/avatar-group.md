# Avatar / AvatarGroup

Initials or image circle.

Source: `component/avatar.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#avatar--avatargroup--initials-or-image-circle) · Example: [`component/button_test.go`](../../component/button_test.go)

## Usage

```go
avatars := kit.NewAvatarGroup(kit.NewAvatar("A"), kit.NewAvatar("B"), kit.NewAvatar("C")).Max(2).Size(24)
```

## Features and API

- `NewAvatar(label string) *Avatar` — `Image(image.Image)`, `Size(px)`, `Ring(bool)`, `BorderColor(c)`
- `NewAvatarGroup(avatars ...*Avatar) *AvatarGroup` — `Max(n)`, `Size(px)`
