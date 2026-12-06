# Questionnaire

Question form.

Source: `component/questionnaire.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#questionnaire--question-form) · Example: [`component/extra_components_test.go`](../../component/extra_components_test.go)

## Usage

```go
q := kit.NewQuestionnaire("Survey").
	AddQuestion("color", "Favorite color", "Red", "Blue").
	AddTextInput("name", "Your name").
	OnSubmit(func(answers map[string]string, w *gpui.Window) {
```

## Features and API

- `NewQuestionnaire(title string) *Questionnaire`
- Setters: `AddQuestion(id, label string, options ...string)` (radio row), `AddTextInput(id, label string)`, `OnSubmit(func(answers map[string]string, w))`, `SubmitLabel(s)`, `SetAnswer(id, value)`, `Answers() map[string]string`
