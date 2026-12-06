# OTP input

Per-cell code entry.

Source: `component/otp_input.go` · [All components](../COMPONENTS.md) · Example: [`component/input_test.go`](../../component/input_test.go)

## Usage

```go
otp := kit.NewOtpInput(4)
```

## Features and API

- `NewOtpInput(length int) *OtpInput`
- Setters: `Value(v string)`, `Text() string`, `Masked()`, `Size`, `Focus(h)`, `OnChange`, `OnKeyDown`
