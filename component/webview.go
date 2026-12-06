package component

import (
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// errWebViewNoNative is returned by script/message calls when this
// platform has no native webview (the rendered fallback cannot run
// page script).
var errWebViewNoNative = errors.New("webview: native webview unavailable on this platform (page scripts do not run in the rendered fallback)")

var errWebViewClosed = errors.New("webview: closed")

// WebViewTheme is the colour scheme a page is shown in, mirroring the
// upstream WebViewState.set_theme values. Auto follows the application
// theme (the rendered fallback) or the system appearance (the native
// view); Light and Dark pin the scheme.
type WebViewTheme int

const (
	// WebViewThemeAuto follows the application theme / system appearance.
	WebViewThemeAuto WebViewTheme = iota
	// WebViewThemeLight pins a light colour scheme.
	WebViewThemeLight
	// WebViewThemeDark pins a dark colour scheme.
	WebViewThemeDark
	// WebViewThemeSystem follows the operating system appearance.
	WebViewThemeSystem
)

// String returns the upstream spelling: "auto", "light", "dark" or
// "system".
func (t WebViewTheme) String() string {
	switch t {
	case WebViewThemeLight:
		return "light"
	case WebViewThemeDark:
		return "dark"
	case WebViewThemeSystem:
		return "system"
	default:
		return "auto"
	}
}

type webMessage struct {
	message string
	source  string
}

type webNavEvent struct {
	url     string
	success bool
}

// WebView hosts a web page, mirroring the upstream gpui-webview
// WebView and its WebViewState surface:
//
//	On Windows and Linux/X11 the page runs in a real native
//	controller hosted by the window (WebView2 / WebKitGTK: script
//	execution, window.ipc messages, native
//	navigation/history/scroll/focus — the same engines and behaviour
//	as the Rust wry-based webview).
//
//	Deployment is the application's choice — go-gpui ships no loader
//	binary and downloads nothing. On Windows, place Microsoft's
//	WebView2Loader.dll next to your executable (or set
//	GO_GPUI_WEBVIEW2_CLIENT_DLL) with the Evergreen runtime
//	installed (in-box on Windows 11). On Linux, install the
//	GTK 3 + WebKitGTK 4.1 runtime libraries; Wayland sessions use
//	the X11 backend under XWayland (pure Wayland falls back).
//
//	Elsewhere (and headlessly) WebView falls back to fetching the
//	page over HTTP and rendering it with the kit HTML renderer:
//	readable text layout, clickable links and images, but no script
//	execution and no page CSS. The fallback still honours history,
//	loading/error pages, zoom and SetTheme.
//
// Only http/https documents load (plus about:blank, and data: only for
// LoadHTML itself): any other scheme is refused, matching the upstream
// native webview's load policy. In native mode a refused LoadURL does
// not navigate and reports through Error, as the upstream shell's
// load_url errors before navigating.
//
// The native view draws above GPUI content inside its bounds (on
// Windows), so GPUI overlays do not appear over the page there — the
// same limitation as upstream on Windows. Keep one WebView per page,
// call Close (or let the window close) to tear it down, and call Hide
// when a page is removed from the tree without closing.
type WebView struct {
	history []string
	index   int

	cache   map[string]*webPage
	pending map[string]bool
	pageCh  chan webFetchResult

	imgCache   map[string]*webImageEntry
	imgPending map[string]bool
	imgCh      chan webImageResult

	navSeq       int
	announcedSeq int
	loading      bool
	zoom         float32
	onLoad       func(url string, w *gpui.Window)

	// Native (WebView2) state. native is created once, on the first
	// build in a window whose platform provides native webviews.
	native     *elements.WebView
	nativeFail bool // creation failed; stay in fallback mode
	msgCh      chan webMessage
	navCh      chan webNavEvent
	onMsg      func(message, source string, w *gpui.Window)
	onNavStart func(url string) bool

	themeMode WebViewTheme
	visible   bool
	closed    bool
	loadErr   string

	focusHandle gpui.FocusHandle
	lastBounds  geometry.Bounds[geometry.Pixels]

	// String-page (LoadHTML) bookkeeping for the fallback and for
	// URLs while the native controller is not ready yet.
	stringEntry string
	stringPage  *webPage
	htmlSeq     int

	expectStringNav bool

	linkEls map[string][]*elements.Div
	scroll  *Scrollable
	// scrollPos saves fallback scroll tops per cache key so
	// Back/Forward restore them (native pages manage this themselves).
	scrollPos map[string]float32

	// winPtr is the most recent window seen at build time, used to wake
	// the window when an async fetch or native event completes.
	winPtr atomic.Pointer[gpui.Window]

	root *elements.Div
}

type webPage struct {
	finalURL string
	title    string
	html     string
	status   int
	errText  string
}

type webFetchResult struct {
	key  string
	seq  int
	page webPage
}

type webImageEntry struct {
	img    image.Image
	done   bool
	failed bool
}

type webImageResult struct {
	key string
	img image.Image
	ok  bool
}

const webViewMaxBody = 8 << 20 // 8 MiB

// NewWebView creates a WebView and starts loading the given URL
// (http/https; a bare host gets https://). Empty means about:blank.
func NewWebView(url string) *WebView {
	v := &WebView{
		cache:       map[string]*webPage{},
		pending:     map[string]bool{},
		pageCh:      make(chan webFetchResult, 16),
		imgCache:    map[string]*webImageEntry{},
		imgPending:  map[string]bool{},
		imgCh:       make(chan webImageResult, 64),
		msgCh:       make(chan webMessage, 1024),
		navCh:       make(chan webNavEvent, 16),
		scrollPos:   map[string]float32{},
		zoom:        1,
		index:       -1,
		visible:     true,
		focusHandle: gpui.NewFocusHandle(),
	}
	v.loadURL(nil, url)
	return v
}

// LoadURL navigates to url (http/https; scheme-less input gets https://,
// localhost gets http://). Other schemes load an error page in the
// fallback, and in native mode are refused without navigating (see
// Error).
func (v *WebView) LoadURL(url string) *WebView {
	v.loadURL(nil, url)
	return v
}

func (v *WebView) loadURL(w *gpui.Window, raw string) {
	if v.closed {
		v.loadErr = errWebViewClosed.Error()
		return
	}
	entry := normalizeWebURL(raw)
	if v.nativeMode() {
		v.history = append(v.history[:v.index+1], entry)
		v.index = len(v.history) - 1
		v.navSeq++
		if !isLoadableWebURL(entry) {
			v.loadErr = fmt.Sprintf("unsupported URL %q: only http and https pages can load", urlScheme(entry))
			v.loading = false
			return
		}
		v.loadErr = ""
		v.loading = true
		if v.native != nil {
			_ = v.native.Navigate(entry)
		}
		return
	}
	v.saveScroll()
	v.history = append(v.history[:v.index+1], entry)
	v.index = len(v.history) - 1
	v.navSeq++
	v.scrollToEntry(entry, false)
	v.ensureLoaded(w, entry)
}

// LoadHTML loads html as the page document (the wry NavigateToString
// equivalent). In the fallback the HTML is rendered immediately.
func (v *WebView) LoadHTML(html string) *WebView {
	if v.closed {
		v.loadErr = errWebViewClosed.Error()
		return v
	}
	v.htmlSeq++
	entry := fmt.Sprintf("about:blank#html-%d", v.htmlSeq)
	page := &webPage{finalURL: "about:blank", title: HTMLTitle(html), html: html}
	v.loadErr = ""
	v.navSeq++
	if v.nativeMode() {
		v.history = append(v.history[:v.index+1], entry)
		v.index = len(v.history) - 1
		v.stringEntry = entry
		v.stringPage = page
		v.expectStringNav = true
		v.loading = true
		if v.native != nil {
			_ = v.native.NavigateToString(html)
		}
		return v
	}
	v.saveScroll()
	v.history = append(v.history[:v.index+1], entry)
	v.index = len(v.history) - 1
	v.stringEntry = entry
	v.stringPage = page
	v.loading = false
	v.scrollToEntry(entry, false)
	return v
}

// URL returns the current page URL (the final URL after redirects when
// loaded). In native mode this is the browser's current source.
func (v *WebView) URL() string {
	if v.useNative() {
		if src, err := v.native.Source(); err == nil && src != "" {
			return src
		}
	}
	if v.index < 0 || v.index >= len(v.history) {
		return ""
	}
	entry := v.history[v.index]
	if entry == v.stringEntry && v.stringPage != nil {
		return v.stringPage.finalURL
	}
	if page := v.cache[webCacheKey(entry)]; page != nil && page.finalURL != "" {
		return page.finalURL
	}
	return entry
}

// Title returns the current page's document title.
func (v *WebView) Title() string {
	if v.useNative() {
		if title, err := v.native.Title(); err == nil {
			return title
		}
	}
	if page := v.currentPage(); page != nil {
		return page.title
	}
	return ""
}

// Error returns the current load error text ("" when loaded fine). In
// native mode this reports refused navigations (unsupported scheme,
// closed) and creation failure; a failed page load itself is reported
// by the browser's own error page.
func (v *WebView) Error() string {
	if v.loadErr != "" {
		return v.loadErr
	}
	if v.useNative() {
		return ""
	}
	if page := v.currentPage(); page != nil {
		return page.errText
	}
	if v.native != nil && v.native.Err() != nil {
		return v.native.Err().Error()
	}
	return ""
}

// Loading reports whether the current page is still fetching/loading.
func (v *WebView) Loading() bool { return v.loading }

// CanGoBack reports whether history has an earlier entry.
func (v *WebView) CanGoBack() bool {
	if v.useNative() && v.native.Available() {
		if ok, err := v.native.CanGoBack(); err == nil {
			return ok
		}
	}
	return v.index > 0
}

// CanGoForward reports whether history has a later entry.
func (v *WebView) CanGoForward() bool {
	if v.useNative() && v.native.Available() {
		if ok, err := v.native.CanGoForward(); err == nil {
			return ok
		}
	}
	return v.index >= 0 && v.index < len(v.history)-1
}

// Back navigates to the previous history entry.
func (v *WebView) Back() *WebView {
	if v.closed {
		return v
	}
	if v.nativeMode() {
		if v.native != nil {
			_ = v.native.GoBack()
			v.loading = true
			v.loadErr = ""
			v.navSeq++
		}
		return v
	}
	if v.index > 0 {
		v.saveScroll()
		v.index--
		v.navSeq++
		v.scrollToEntry(v.history[v.index], true)
		v.ensureLoaded(nil, v.history[v.index])
	}
	return v
}

// Forward navigates to the next history entry.
func (v *WebView) Forward() *WebView {
	if v.closed {
		return v
	}
	if v.nativeMode() {
		if v.native != nil {
			_ = v.native.GoForward()
			v.loading = true
			v.loadErr = ""
			v.navSeq++
		}
		return v
	}
	if v.index < len(v.history)-1 {
		v.saveScroll()
		v.index++
		v.navSeq++
		v.scrollToEntry(v.history[v.index], true)
		v.ensureLoaded(nil, v.history[v.index])
	}
	return v
}

// Reload refetches the current page, bypassing the cache (in native
// mode, the browser's reload).
func (v *WebView) Reload() *WebView {
	if v.closed || v.index < 0 || v.index >= len(v.history) {
		return v
	}
	if v.nativeMode() {
		if v.native != nil {
			_ = v.native.Reload()
			v.loading = true
			v.loadErr = ""
			v.navSeq++
		}
		return v
	}
	entry := v.history[v.index]
	if entry == v.stringEntry {
		return v // string pages are already in hand
	}
	delete(v.cache, webCacheKey(entry))
	delete(v.pending, webCacheKey(entry))
	v.navSeq++
	v.ensureLoaded(nil, entry)
	return v
}

// SetZoom sets the page zoom factor (1 is natural size). In native
// mode the engine scales the page itself; in the fallback the page
// text re-renders at the scaled font size.
func (v *WebView) SetZoom(z float32) *WebView {
	if z > 0 {
		v.zoom = z
		if v.native != nil {
			v.native.SetZoom(float64(z))
		}
	}
	return v
}

// Zoom returns the current zoom factor.
func (v *WebView) Zoom() float32 {
	if v.native != nil {
		return float32(v.native.Zoom())
	}
	return v.zoom
}

// SetTheme sets the colour scheme the page is shown in: Auto follows
// the application theme, System the operating system, Light/Dark pin
// the scheme. The rendered fallback applies Light/Dark by rendering
// with the default light/dark palette; the native view follows the
// system appearance (WebView2's preferred-colour-scheme profile API
// is not driven yet), so Light/Dark there only record the choice.
func (v *WebView) SetTheme(t WebViewTheme) *WebView {
	v.themeMode = t
	return v
}

// Theme returns the colour-scheme mode set with SetTheme.
func (v *WebView) Theme() WebViewTheme { return v.themeMode }

// pageTheme resolves the theme the fallback renders with.
func (v *WebView) pageTheme(w *gpui.Window) *theme.Theme {
	switch v.themeMode {
	case WebViewThemeLight:
		return theme.Light()
	case WebViewThemeDark:
		return theme.Dark()
	default:
		return themed(w)
	}
}

// OnLoad registers a handler fired with the URL each time a document
// finishes loading (including back/forward cache hits in the
// fallback, and each finished native navigation).
func (v *WebView) OnLoad(f func(url string, w *gpui.Window)) *WebView {
	v.onLoad = f
	return v
}

// OnMessage registers a handler for text a page sends with
// window.ipc.postMessage(text) (native mode only; the fallback runs
// no page script, so it never fires). source is the sending
// document's URL.
func (v *WebView) OnMessage(f func(message, source string, w *gpui.Window)) *WebView {
	v.onMsg = f
	return v
}

// OnNavigationStarting registers the navigation policy hook: return
// false to cancel a navigation (initial loads, link clicks,
// redirects, window.open). The default policy allows http/https and
// about: pages only, matching upstream. A custom handler replaces
// the default entirely.
func (v *WebView) OnNavigationStarting(f func(url string) bool) *WebView {
	v.onNavStart = f
	return v
}

// EvaluateScript runs script in the page (native mode only). cb, when
// non-nil, receives the JSON-encoded result or the evaluation error.
// Without a native webview cb receives errWebViewNoNative.
func (v *WebView) EvaluateScript(script string, cb func(result string, err error)) *WebView {
	if v.closed {
		if cb != nil {
			cb("", errWebViewClosed)
		}
		return v
	}
	if v.useNative() {
		v.native.ExecuteScript(script, cb)
		return v
	}
	if cb != nil {
		if v.native != nil && v.native.Err() != nil {
			cb("", v.native.Err())
		} else {
			cb("", errWebViewNoNative)
		}
	}
	return v
}

// PostMessage sends text to the page's web-message listeners
// (window.chrome.webview message events; native mode only).
func (v *WebView) PostMessage(text string) error {
	if v.closed {
		return errWebViewClosed
	}
	if v.useNative() {
		return v.native.PostMessage(text)
	}
	return errWebViewNoNative
}

// Show makes the webview visible (the default).
func (v *WebView) Show() *WebView { return v.SetVisible(true) }

// Hide makes the webview invisible without unloading the page. Call
// Hide (or Close) when the webview leaves the tree: a native child
// window is not hidden by GPUI painting alone.
func (v *WebView) Hide() *WebView { return v.SetVisible(false) }

// SetVisible sets native/fallback visibility.
func (v *WebView) SetVisible(vis bool) *WebView {
	v.visible = vis
	if v.native != nil {
		v.native.SetVisible(vis)
	}
	return v
}

// Visible reports the visibility set with Show/Hide/SetVisible.
func (v *WebView) Visible() bool { return v.visible }

// Bounds returns the webview bounds from the most recent frame.
func (v *WebView) Bounds() geometry.Bounds[geometry.Pixels] {
	if v.native != nil {
		if b := v.native.Bounds(); b.Size.Width.AsF32() > 0 || b.Size.Height.AsF32() > 0 {
			return b
		}
	}
	return v.lastBounds
}

// FocusHandle returns the webview's GPUI focus handle.
func (v *WebView) FocusHandle() gpui.FocusHandle { return v.focusHandle }

// Focus gives the page keyboard focus: GPUI focus moves to the
// webview handle and the native page receives MoveFocus.
func (v *WebView) Focus(w *gpui.Window) *WebView {
	if w != nil {
		w.Focus(v.focusHandle)
	}
	if v.useNative() {
		_ = v.native.Focus()
	}
	return v
}

// NativeElement returns the underlying native webview element, or nil
// when this platform has no native webview (headless, non-Windows) or
// it has not been created yet (before the first frame in a native
// window). This is the raw escape hatch, mirroring upstream's raw
// wry view access.
func (v *WebView) NativeElement() *elements.WebView { return v.native }

// Close tears the webview down: the native controller is closed and
// released. It is idempotent; the window closing also closes any
// webview it hosts.
func (v *WebView) Close() {
	if v.closed {
		return
	}
	v.closed = true
	if v.native != nil {
		v.native.Close()
	}
}

func (v *WebView) currentEntry() string {
	if v.index < 0 || v.index >= len(v.history) {
		return ""
	}
	return v.history[v.index]
}

func (v *WebView) currentPage() *webPage {
	if v.index < 0 || v.index >= len(v.history) {
		return nil
	}
	entry := v.history[v.index]
	if entry == v.stringEntry && v.stringPage != nil {
		return v.stringPage
	}
	return v.cache[webCacheKey(entry)]
}

// normalizeWebURL canonicalizes a user-typed address: bare hosts get
// https:// (localhost/127.0.0.1 get http://), fragments are kept in the
// display URL but stripped from the cache key.
func normalizeWebURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "about:blank"
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "about:") {
		return "about:blank"
	}
	if !strings.Contains(s, "://") {
		if strings.HasPrefix(s, "localhost") || strings.HasPrefix(s, "127.") || strings.HasPrefix(s, "[::1]") {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}
	return s
}

func webCacheKey(entry string) string {
	if i := strings.Index(entry, "#"); i >= 0 {
		return entry[:i]
	}
	return entry
}

func urlScheme(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Scheme != "" {
		return u.Scheme
	}
	return raw
}

// isLoadableWebURL reports whether the native navigation policy
// allows url: http/https with a host, or an about: page.
func isLoadableWebURL(raw string) bool {
	if strings.HasPrefix(strings.ToLower(raw), "about:") {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// navigationAllowed applies the navigation policy for the native
// controller.
func (v *WebView) navigationAllowed(rawURL string) bool {
	if v.onNavStart != nil {
		return v.onNavStart(rawURL)
	}
	if v.expectStringNav && strings.HasPrefix(rawURL, "data:text/html") {
		v.expectStringNav = false
		return true
	}
	return isLoadableWebURL(rawURL)
}

// nativeCapable reports whether the most recently seen window's
// platform can host a native webview.
func (v *WebView) nativeCapable() bool {
	w := v.winPtr.Load()
	if w == nil {
		return false
	}
	_, ok := w.PlatformWindow().(platform.WebViewProvider)
	return ok
}

// useNative reports whether a native controller is live.
func (v *WebView) useNative() bool {
	return v.native != nil && !v.closed && !v.nativeFail && v.native.Err() == nil
}

// nativeMode reports whether navigation should go to the native view
// (created and live, or expected on the next build in this window).
func (v *WebView) nativeMode() bool {
	if v.useNative() {
		return true
	}
	return v.native == nil && !v.nativeFail && !v.closed && v.nativeCapable()
}

func (v *WebView) ensureLoaded(w *gpui.Window, entry string) {
	key := webCacheKey(entry)
	if page, ok := v.cache[key]; ok && page != nil {
		v.loading = false
		return
	}
	if v.pending[key] {
		v.loading = true
		return
	}
	if strings.HasPrefix(key, "about:") {
		v.cache[key] = &webPage{finalURL: key}
		v.loading = false
		return
	}
	u, err := url.Parse(key)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		scheme := key
		if err == nil {
			scheme = u.Scheme
		}
		v.cache[key] = &webPage{
			finalURL: key,
			errText:  fmt.Sprintf("unsupported URL %q: only http and https pages can load", scheme),
		}
		v.loading = false
		return
	}
	v.pending[key] = true
	v.loading = true
	seq := v.navSeq
	go v.fetchPage(w, key, seq)
}

func (v *WebView) fetchPage(w *gpui.Window, key string, seq int) {
	page := webPage{finalURL: key}
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, key, nil)
	if err != nil {
		page.errText = err.Error()
		v.pageCh <- webFetchResult{key: key, seq: seq, page: page}
		v.kick(w)
		return
	}
	req.Header.Set("User-Agent", "go-gpui-kit WebView")
	resp, err := client.Do(req)
	if err != nil {
		page.errText = err.Error()
		v.pageCh <- webFetchResult{key: key, seq: seq, page: page}
		v.kick(w)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, webViewMaxBody))
	if err != nil {
		page.errText = err.Error()
		v.pageCh <- webFetchResult{key: key, seq: seq, page: page}
		v.kick(w)
		return
	}
	page.status = resp.StatusCode
	if resp.Request != nil && resp.Request.URL != nil {
		page.finalURL = resp.Request.URL.String()
	}
	ct := resp.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "html") || ct == "":
		page.html = string(body)
		page.title = HTMLTitle(page.html)
	case strings.Contains(ct, "text/plain"):
		page.html = "<pre>" + escapeHTML(string(body)) + "</pre>"
	default:
		page.errText = fmt.Sprintf("unsupported content type %q (HTTP %d)", ct, resp.StatusCode)
	}
	v.pageCh <- webFetchResult{key: key, seq: seq, page: page}
	v.kick(w)
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

// kick requests a repaint after an async fetch or native event.
func (v *WebView) kick(w *gpui.Window) {
	if w == nil {
		w = v.winPtr.Load()
	}
	if w != nil {
		w.ScheduleAfter(0, func(win *gpui.Window) { win.Refresh() })
	}
}

// drainResults folds completed fetches into the cache and announces loads
// for the current navigation.
func (v *WebView) drainResults(w *gpui.Window) {
	for {
		select {
		case res := <-v.pageCh:
			delete(v.pending, res.key)
			v.cache[res.key] = &res.page
			if res.seq == v.navSeq && v.index >= 0 && webCacheKey(v.history[v.index]) == res.key {
				v.loading = false
			}
		default:
			goto images
		}
	}
images:
	for {
		select {
		case res := <-v.imgCh:
			delete(v.imgPending, res.key)
			v.imgCache[res.key] = &webImageEntry{img: res.img, done: true, failed: !res.ok}
		default:
			return
		}
	}
}

func (v *WebView) announceLoad(w *gpui.Window) {
	if v.onLoad == nil || v.announcedSeq >= v.navSeq || v.loading {
		return
	}
	if v.currentPage() == nil {
		return
	}
	v.announcedSeq = v.navSeq
	v.onLoad(v.URL(), w)
}

// drainNative folds native completions/messages recorded by the COM
// handlers and delivers them on the UI thread (during build).
func (v *WebView) drainNative(w *gpui.Window) {
	for {
		select {
		case ev := <-v.navCh:
			v.loading = false
			if v.onLoad != nil {
				v.onLoad(ev.url, w)
			}
		default:
			goto msgs
		}
	}
msgs:
	for {
		select {
		case m := <-v.msgCh:
			if v.onMsg != nil {
				v.onMsg(m.message, m.source, w)
			}
		default:
			return
		}
	}
}

// saveScroll records the fallback scroll top for the current entry.
func (v *WebView) saveScroll() {
	if v.scroll == nil || v.index < 0 || v.index >= len(v.history) {
		return
	}
	v.scrollPos[webCacheKey(v.history[v.index])] = v.scroll.Handle().Top().AsF32()
}

// scrollToEntry applies the fallback scroll top for entry: the saved
// top when restoring (Back/Forward), the top otherwise.
func (v *WebView) scrollToEntry(entry string, restore bool) {
	if v.scroll == nil {
		return
	}
	top := float32(0)
	if restore {
		top = v.scrollPos[webCacheKey(entry)]
	}
	v.scroll.Handle().SetTop(geometry.Px(top))
}

// ElementID implements gpui.Element.
func (v *WebView) ElementID() gpui.ElementId {
	if v.root == nil {
		return gpui.ElementId{}
	}
	return v.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (v *WebView) RequestLayout(w *gpui.Window) { v.root = mountRoot(v.build(w), w) }

// Prepaint implements gpui.Element.
func (v *WebView) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	v.lastBounds = bounds
	prepaintRoot(v.root, w, bounds)
	// Native creation happens in the child's prepaint; if it just
	// failed, redraw so the next frame builds the fallback instead.
	if v.native != nil && v.native.Err() != nil && !v.nativeFail {
		v.nativeFail = true
		w.Refresh()
	}
}

// Paint implements gpui.Element.
func (v *WebView) Paint(w *gpui.Window) { v.root.Paint(w) }

func (v *WebView) build(w *gpui.Window) *elements.Div {
	v.winPtr.Store(w)
	if v.closed {
		root := elements.NewDiv()
		root.ID(idFor("webview", 0))
		st := root.StyleRef()
		st.FlexCol()
		st.Size_Full()
		st.MinH(px(0))
		return root
	}
	if v.useNative() || v.nativeEligible(w) {
		v.drainNative(w)
		return v.buildNative(w)
	}
	v.drainResults(w)
	v.announceLoad(w)
	return v.buildFallback(w)
}

func (v *WebView) nativeEligible(w *gpui.Window) bool {
	if v.native != nil {
		return v.native.Err() == nil && !v.nativeFail
	}
	if v.closed || v.nativeFail {
		return false
	}
	_, ok := w.PlatformWindow().(platform.WebViewProvider)
	return ok
}

func (v *WebView) buildNative(w *gpui.Window) *elements.Div {
	t := themed(w)
	if v.native == nil {
		native := elements.NewWebView()
		native.StyleRef().Size_Full()
		native.SetNavigationCompletedHandler(func(url string, success bool) {
			select {
			case v.navCh <- webNavEvent{url: url, success: success}:
			default:
			}
			v.kick(nil)
		})
		native.SetWebMessageHandler(func(message, source string) {
			// Bounded queue: a page flooding messages past the
			// script's drain rate drops the excess, as upstream.
			select {
			case v.msgCh <- webMessage{message: message, source: source}:
			default:
			}
			v.kick(nil)
		})
		native.SetNavigationStartingHandler(func(rawURL string) bool {
			return v.navigationAllowed(rawURL)
		})
		native.SetNewWindowHandler(func(rawURL string) bool {
			// Single-view host: window.open requests navigate this
			// view (when the policy allows) and never spawn a
			// separate browser window.
			if v.navigationAllowed(rawURL) {
				v.LoadURL(rawURL)
			}
			return true
		})
		if v.zoom != 1 {
			native.SetZoom(float64(v.zoom))
		}
		native.SetVisible(v.visible)
		v.native = native
		if entry := v.currentEntry(); entry != "" {
			if entry == v.stringEntry && v.stringPage != nil {
				v.expectStringNav = true
				_ = native.NavigateToString(v.stringPage.html)
			} else {
				_ = native.Navigate(entry)
			}
		}
	}

	root := elements.NewDiv()
	root.ID(idFor("webview", 0))
	st := root.StyleRef()
	st.FlexCol()
	st.Size_Full()
	st.MinH(px(0))
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	root.TrackFocus(v.focusHandle)
	root.Child(v.native)
	return root
}

func (v *WebView) buildFallback(w *gpui.Window) *elements.Div {
	t := v.pageTheme(w)

	// If native creation was expected but never happened (or failed
	// after navigation calls that only recorded history), make sure
	// the current entry is actually loading.
	if entry := v.currentEntry(); entry != "" && entry != v.stringEntry && v.currentPage() == nil {
		if !v.pending[webCacheKey(entry)] {
			v.ensureLoaded(w, entry)
		}
	}

	root := elements.NewDiv()
	root.ID(idFor("webview", 0))
	st := root.StyleRef()
	st.FlexCol()
	st.Size_Full()
	st.MinH(px(0))
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	root.TrackFocus(v.focusHandle)

	if !v.visible {
		return root
	}

	if v.loading {
		bar := elements.NewDiv()
		bar.StyleRef().H(px(2))
		bar.StyleRef().W_Full()
		bar.StyleRef().BgColor(t.PrimaryBackground)
		root.Child(bar)
	}

	page := v.currentPage()
	var content gpui.Element
	switch {
	case page != nil && page.errText != "":
		content = v.errorPage(w, t, page)
	case page != nil:
		v.linkEls = map[string][]*elements.Div{}
		opts := htmlOptions{
			base:  page.finalURL,
			scale: v.zoom,
			onLink: func(url string) {
				v.loadURL(w, url)
				w.Refresh()
			},
			onLinkRegister: func(url string, el *elements.Div) {
				v.linkEls[url] = append(v.linkEls[url], el)
			},
			imageFor: func(url, alt string, widthAttr int) gpui.Element {
				return v.imageElement(w, t, url, alt, widthAttr)
			},
		}
		inner := htmlRenderThemed(w, page.html, opts, t)
		pad := elements.NewDiv()
		pad.StyleRef().P_6()
		pad.StyleRef().W_Full()
		pad.Child(inner)
		content = pad
	case v.loading:
		content = v.loadingPage(w, t)
	default:
		content = v.errorPage(w, t, &webPage{finalURL: v.URL(), errText: "no page loaded"})
	}

	if v.scroll == nil {
		v.scroll = NewScrollable(content).Vertical()
		v.scrollToEntry(v.currentEntry(), true)
	} else {
		v.scroll.Content(content)
	}
	root.Child(v.scroll)
	return root
}

func (v *WebView) loadingPage(w *gpui.Window, t *theme.Theme) gpui.Element {
	col := elements.NewDiv().FlexCol().ItemsCenter().JustifyCenter().Gap_2().P_6().W_Full()
	col.Child(NewLabel("Loading…").Muted())
	col.Child(NewLabel(v.URL()).Muted().Size(SizeXs))
	return col
}

func (v *WebView) errorPage(w *gpui.Window, t *theme.Theme, page *webPage) gpui.Element {
	col := elements.NewDiv().FlexCol().Gap_2().P_6().W_Full()
	col.Child(NewLabel("Page failed to load").SemiBold().Size(SizeLg))
	col.Child(NewLabel(page.finalURL).Muted())
	if page.errText != "" {
		col.Child(NewLabel(page.errText).Muted().Size(SizeSm))
	}
	retry := NewButton("Reload").Variant(ButtonGhost).Size(SizeSm).
		OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
			v.Reload()
			win.Refresh()
		})
	col.Child(retry)
	return col
}

// imageElement renders a cached image or a placeholder (starting the
// fetch on first sight).
func (v *WebView) imageElement(w *gpui.Window, t *theme.Theme, url, alt string, widthAttr int) gpui.Element {
	if entry := v.imgCache[url]; entry != nil && entry.done && !entry.failed && entry.img != nil {
		img := NewImage(entry.img)
		if widthAttr > 0 {
			img.Width(float32(widthAttr))
		} else if bw := entry.img.Bounds().Dx(); bw > 640 {
			img.Width(640)
		}
		return img
	}
	if !v.imgPending[url] {
		if _, cached := v.imgCache[url]; !cached {
			v.imgPending[url] = true
			go v.fetchImage(w, url)
		}
	}
	return htmlImagePlaceholder(t, alt, widthAttr)
}

func (v *WebView) fetchImage(w *gpui.Window, url string) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		v.imgCh <- webImageResult{key: url}
		v.kick(w)
		return
	}
	req.Header.Set("User-Agent", "go-gpui-kit WebView")
	resp, err := client.Do(req)
	if err != nil {
		v.imgCh <- webImageResult{key: url}
		v.kick(w)
		return
	}
	defer resp.Body.Close()
	img, _, err := image.Decode(io.LimitReader(resp.Body, webViewMaxBody))
	if err != nil {
		v.imgCh <- webImageResult{key: url}
		v.kick(w)
		return
	}
	v.imgCh <- webImageResult{key: url, img: img, ok: true}
	v.kick(w)
}
