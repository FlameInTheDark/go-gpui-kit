package component

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

type webviewTestServer struct {
	*httptest.Server
	mu   sync.Mutex
	hits map[string]int
}

func newWebviewTestServer(t *testing.T) *webviewTestServer {
	t.Helper()
	s := &webviewTestServer{hits: map[string]int{}}
	// 2x2 red PNG payload.
	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	pngBytes := pngBuf.Bytes()

	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits[r.URL.Path]++
		s.mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, "<html><head><title>Home</title></head><body>"+
				"<h1>Welcome</h1>"+
				"<p>See the <a href=\"/two\">second page</a> for more.</p>"+
				"<p><img src=\"/img.png\" alt=\"dot\"></p>"+
				"<pre>code line</pre></body></html>")
		case "/two":
			fmt.Fprint(w, "<html><head><title>Two</title></head><body><p>Second page here.</p></body></html>")
		case "/img.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(pngBytes)
		case "/redir":
			http.Redirect(w, r, "/", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *webviewTestServer) hitCount(path string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits[path]
}

func pollWebview(t *testing.T, win *gpui.Window, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		win.Draw()
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestWebViewLoadsAndNavigates(t *testing.T) {
	srv := newWebviewTestServer(t)
	v := NewWebView(srv.URL + "/")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })

	pollWebview(t, win, "home page load", func() bool { return v.Title() == "Home" })
	if v.URL() != srv.URL+"/" {
		t.Fatalf("URL = %q, want %q", v.URL(), srv.URL+"/")
	}
	if v.Loading() {
		t.Fatal("still loading after title arrived")
	}
	if v.Error() != "" {
		t.Fatalf("Error = %q, want empty", v.Error())
	}
	if srv.hitCount("/") != 1 {
		t.Fatalf("home hits = %d, want 1", srv.hitCount("/"))
	}

	// Click the link to /two.
	segs := v.linkEls[srv.URL+"/two"]
	if len(segs) == 0 {
		t.Fatalf("no link segment registered for /two (links=%v)", v.linkEls)
	}
	b := win.ElementBounds(segs[0])
	center := geometry.PointPixels(b.Origin.X.AsF32()+b.Size.Width.AsF32()/2, b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2)
	win.HandleInput(platform.MouseMoveEvent{Position: center})
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: center, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: center, ClickCount: 1})
	pollWebview(t, win, "second page load", func() bool { return v.Title() == "Two" })
	if !v.CanGoBack() {
		t.Fatal("CanGoBack = false after link navigation")
	}

	// Back uses the cache (no new fetch), forward returns.
	v.Back()
	pollWebview(t, win, "back to home", func() bool { return v.Title() == "Home" })
	if srv.hitCount("/") != 1 {
		t.Fatalf("home hits after Back = %d, want 1 (cache)", srv.hitCount("/"))
	}
	if !v.CanGoForward() {
		t.Fatal("CanGoForward = false after Back")
	}
	v.Forward()
	pollWebview(t, win, "forward to two", func() bool { return v.Title() == "Two" })

	// Reload refetches.
	v.Reload()
	pollWebview(t, win, "reload", func() bool { return srv.hitCount("/two") >= 2 && v.Title() == "Two" })
}

func TestWebViewRejectsNonWebSchemes(t *testing.T) {
	v := NewWebView("https://example.com/")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })
	win.Draw()

	v.LoadURL("file:///etc/passwd")
	win.Draw()
	if v.Error() == "" {
		t.Fatal("file: URL did not produce a load error")
	}
	if v.Loading() {
		t.Fatal("still loading after scheme rejection")
	}
}

func TestWebViewImageLoads(t *testing.T) {
	srv := newWebviewTestServer(t)
	v := NewWebView(srv.URL + "/")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })

	pollWebview(t, win, "home load", func() bool { return v.Title() == "Home" })
	pollWebview(t, win, "image fetch", func() bool {
		e := v.imgCache[srv.URL+"/img.png"]
		return e != nil && e.done && !e.failed && e.img != nil
	})
}

func TestWebViewThemeVisibilityAndBounds(t *testing.T) {
	v := NewWebView("about:blank")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })
	win.Draw()

	if v.Theme() != WebViewThemeAuto || v.Theme().String() != "auto" {
		t.Fatalf("default theme = %v (%q), want auto", v.Theme(), v.Theme().String())
	}
	v.SetTheme(WebViewThemeDark)
	if v.Theme() != WebViewThemeDark || v.Theme().String() != "dark" {
		t.Fatalf("theme after SetTheme(Dark) = %v (%q), want dark", v.Theme(), v.Theme().String())
	}
	win.Draw() // forced-theme fallback frame must build

	if !v.Visible() {
		t.Fatal("Visible = false before Hide, want true")
	}
	v.Hide()
	if v.Visible() {
		t.Fatal("Visible = true after Hide, want false")
	}
	win.Draw() // hidden build must not panic
	v.Show()
	if !v.Visible() {
		t.Fatal("Visible = false after Show, want true")
	}
	win.Draw()

	b := v.Bounds()
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		t.Fatalf("Bounds after draw = %v, want non-zero size", b)
	}
	if v.NativeElement() != nil {
		t.Fatal("NativeElement non-nil on headless platform, want nil (fallback)")
	}
	if !v.FocusHandle().IsValid() {
		t.Fatal("FocusHandle invalid, want a minted handle")
	}
}

func TestWebViewLoadHTMLEvaluateAndPostFallback(t *testing.T) {
	v := NewWebView("about:blank")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })
	win.Draw()

	v.LoadHTML(`<html><head><title>String Page</title></head><body><p>hello string</p></body></html>`)
	win.Draw()
	if v.Title() != "String Page" {
		t.Fatalf("Title = %q, want String Page", v.Title())
	}
	if v.URL() != "about:blank" {
		t.Fatalf("URL = %q, want about:blank", v.URL())
	}
	if v.Loading() {
		t.Fatal("Loading = true after LoadHTML, want false")
	}

	// Scripts cannot run in the rendered fallback: the callback
	// receives an error rather than a fabricated result.
	var scriptErr error
	scriptRan := false
	v.EvaluateScript("document.title", func(result string, err error) {
		scriptRan = true
		scriptErr = err
		if result != "" {
			t.Fatalf("fallback script result = %q, want empty", result)
		}
	})
	if !scriptRan || scriptErr == nil {
		t.Fatalf("fallback EvaluateScript ran=%v err=%v, want callback with error", scriptRan, scriptErr)
	}
	if err := v.PostMessage("hello"); err == nil {
		t.Fatal("fallback PostMessage err = nil, want error")
	}
}

func TestWebViewClose(t *testing.T) {
	v := NewWebView("about:blank")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })
	win.Draw()

	v.Close()
	v.Close() // idempotent
	win.Draw()
	v.LoadURL("https://example.com/")
	if v.Error() == "" {
		t.Fatal("Error empty after LoadURL on closed webview, want closed error")
	}
	if err := v.PostMessage("x"); err == nil {
		t.Fatal("PostMessage on closed webview err = nil, want error")
	}
}

func TestWebViewRedirectFinalURL(t *testing.T) {
	srv := newWebviewTestServer(t)
	v := NewWebView(srv.URL + "/redir")
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return v })

	pollWebview(t, win, "redirect landing on home", func() bool { return v.Title() == "Home" })
	if v.URL() != srv.URL+"/" {
		t.Fatalf("URL after redirect = %q, want %q", v.URL(), srv.URL+"/")
	}
}
