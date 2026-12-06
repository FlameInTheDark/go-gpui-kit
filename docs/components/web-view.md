# WebView

Web page view.

Source: `component/webview.go`, `html.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#webview--web-page-view) · Example: [`examples/webview/main.go`](../../examples/webview/main.go)

## Usage

```go
e.view = component.NewWebView("https://gpui-kit.com").OnLoad(func(url string, w *gpui.Window) {
	e.address.SetText(url)
})
```

## Features and API

- `NewWebView(url string) *WebView` — loads the URL (http/https; scheme-less input gets https://, localhost gets http://). On Windows (WebView2) and Linux/X11 (WebKitGTK) the page runs in a native controller hosted by go-gpui (scripts, `window.ipc.postMessage`, native history/scroll/focus); on other platforms and headlessly it fetches the page and renders it with the kit HTML renderer in an internal scroll viewport
- Native deployment (nothing is shipped in these repositories and nothing is downloaded at runtime — you decide):
  - Windows: the Evergreen WebView2 Runtime must be installed (in-box on Windows 11). go-gpui loads `WebView2Loader.dll` from `$GO_GPUI_WEBVIEW2_CLIENT_DLL`, else from next to your executable, else from `$WEBVIEW2_BROWSER_EXECUTABLE_FOLDER`. To enable the native view, copy Microsoft's redistributable x64 `WebView2Loader.dll` (from the `Microsoft.Web.WebView2` NuGet package, `build\native\x64\WebView2Loader.dll`, or the WebView2 SDK) next to your `.exe` in your own build/packaging. Without it the component uses the rendered fallback. Also set `GPUI_DISABLE_DIRECT_COMPOSITION=true` before opening windows that host a webview
  - Linux: install GTK 3 + WebKitGTK 4.1 runtime libraries (e.g. Debian/Ubuntu: `libwebkit2gtk-4.1-0`, `libgtk-3-0`). The X11 backend embeds the page; the auto backend prefers X11 (XWayland covers Wayland desktops). On a pure Wayland session there is no cross-client embedding (same limitation as upstream), so the rendered fallback is used
- Navigation: `LoadURL(url)`, `LoadHTML(html)`, `Back()`, `Forward()`, `Reload()`, `CanGoBack()`, `CanGoForward()`, `URL()`, `Title()`, `Loading()`, `Error()`
- Page bridge (native only): `EvaluateScript(script, cb)` (cb receives the JSON-encoded result), `PostMessage(text) error`, `OnMessage(func(message, source string, w))` for `window.ipc.postMessage(text)`, `OnNavigationStarting(func(url string) bool)` policy hook (false cancels; `window.open` navigates the same view when allowed)
- `SetZoom(z)` / `Zoom()` — native page zoom, or scaled fallback text sizes
- `SetTheme(WebViewTheme)` / `Theme()` — `WebViewThemeAuto|Light|Dark|System` (`String()` gives the upstream spelling); the fallback applies Light/Dark palettes, the native view follows the system appearance
- `Show()` / `Hide()` / `SetVisible(bool)` / `Visible()`, `Bounds()`, `Focus(w)`, `FocusHandle()`, `NativeElement()` (the raw native element, nil when unavailable), `Close()`
- `OnLoad(func(url string, w))` — fires when a document finishes loading, including back/forward cache hits
- `HTML(w, src)` renders an HTML fragment/document as themed elements (headings, paragraphs with styled inline runs and clickable links, lists, quotes, code blocks, rules, tables, images); `HTMLTitle(src)` extracts the document title
- Only http/https (and about:blank) load; other schemes are refused (error page in the fallback, no-navigation + `Error()` natively). The fallback renders readable text layout — scripts do not run and CSS is ignored there. On Windows the native page draws above GPUI content in its bounds, so overlays do not appear over it (the upstream Windows limitation); set `GPUI_DISABLE_DIRECT_COMPOSITION=true` before opening windows that host a webview
