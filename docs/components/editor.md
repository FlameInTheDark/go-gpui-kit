# Editor

Code editor surface.

Source: `component/editor.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#editor--code-editor-surface) · Example: [`examples/editor/main.go`](../../examples/editor/main.go)

## Usage

```go
e.editor = component.NewEditor("rust", "").
	Placeholder("Enter your code here...").
	LineNumbers(true).
	IndentGuides(true).
	SoftWrap(false).
	Folding(true).
	TabSize(4)
```

## Features and API

- `NewEditor(language, value string) *Editor` — line-number gutter, syntax coloring, caret/selection, multi-cursor, columnar selection, folding, soft wrap, search/replace, completion/code-action/definition providers, diagnostics
- Setters: `LineNumbers(bool)`, `IndentGuides(bool)`, `SoftWrap(bool)`, `Folding(bool)`, `ShowWhitespaces(bool)`, `ReadOnly(bool)`, `TabSize(n)`, `ScrollBeyond(n)`, `Placeholder(s)`, `Language(s)`, `OnChange(func(value string, w))`
- Content/caret: `Text()`, `SetValue(v)`, `Value(v)`, `ApplyEdit(start, end, replacement)`, `CursorPosition()`, `SetCursorPosition(line, col)`, `Select(start, end)`, `Selection() (string, bool)`
- Search: `Search(query, caseInsensitive)`, `SearchNext()`, `SearchPrevious()`, `ReplaceSearch(replacement, w)`, `ReplaceAllSearch(replacement, w)`, `CloseSearch()`
- Folding: `FoldAll()`, `UnfoldAll()`, `SetFolded(line, bool)`, `Folded(line)`; providers: `SetCompletionProvider`, `SetCodeActionProvider`, `SetDefinitionProvider`, `SetInlineProvider`, `SetDiagnostics`/`Diagnostics()`
- `Focus(w)`, `FocusHandle()`; create once outside the render function (stateful)
