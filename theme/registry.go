package theme

import (
	"sort"
	"sync"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

var (
	mu           sync.RWMutex
	defaultTheme *Theme
	perApp       = map[*app.App]*Theme{}
	registry     = map[string]*Theme{}
	observers    []func(*Theme)
)

func init() {
	defaultTheme = Light()
	Register(defaultTheme)
	Register(Dark())
	for _, t := range embedded() {
		Register(t)
	}
}

// Set installs t as the global default theme (used by every window without
// a per-app override) and notifies observers.
func Set(t *Theme) {
	t.Resolve()
	mu.Lock()
	defaultTheme = t
	if t.Name != "" {
		registry[keyOf(t.Name)] = t
	}
	obs := append([]func(*Theme){}, observers...)
	mu.Unlock()
	for _, f := range obs {
		f(t)
	}
}

// SetByName activates a registered theme by name. It reports whether the
// name was found. Names are matched case-insensitively.
func SetByName(name string) bool {
	mu.Lock()
	t, ok := registry[keyOf(name)]
	if ok {
		defaultTheme = t
	}
	obs := append([]func(*Theme){}, observers...)
	mu.Unlock()
	if !ok {
		return false
	}
	for _, f := range obs {
		f(t)
	}
	return true
}

// Register adds a theme to the registry without activating it.
func Register(t *Theme) {
	t.Resolve()
	mu.Lock()
	if t.Name != "" {
		registry[keyOf(t.Name)] = t
	}
	mu.Unlock()
}

// Get returns the registered theme with the given name (nil if absent).
func Get(name string) *Theme {
	mu.RLock()
	defer mu.RUnlock()
	return registry[keyOf(name)]
}

// Themes lists registered theme names sorted alphabetically.
func Themes() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, registry[k].Name)
	}
	sort.Strings(out)
	return out
}

// Active returns the theme in effect for the window's application: the
// per-app override when set, otherwise the global default.
func Active(w *gpui.Window) *Theme {
	if w != nil {
		if a := w.App(); a != nil {
			if t := ForApp(a); t != nil {
				return t
			}
		}
	}
	mu.RLock()
	defer mu.RUnlock()
	return defaultTheme
}

// Global returns the global default theme.
func Global() *Theme {
	mu.RLock()
	defer mu.RUnlock()
	return defaultTheme
}

// ForApp returns the per-app override or nil.
func ForApp(a *app.App) *Theme {
	mu.RLock()
	defer mu.RUnlock()
	return perApp[a]
}

// SetForApp pins a theme to one application (every window of it). A nil
// theme clears the override.
func SetForApp(a *app.App, t *Theme) {
	if t != nil {
		t.Resolve()
	}
	mu.Lock()
	if t == nil {
		delete(perApp, a)
	} else {
		perApp[a] = t
	}
	mu.Unlock()
}

// OnChange subscribes f to theme switches (global Set/SetByName). The
// returned func unsubscribes.
func OnChange(f func(*Theme)) func() {
	mu.Lock()
	observers = append(observers, f)
	n := len(observers) - 1
	mu.Unlock()
	return func() {
		mu.Lock()
		if n < len(observers) && observers[n] != nil {
			observers[n] = nil
		}
		mu.Unlock()
	}
}

// Init re-registers the built-in themes and activates the current default.
// Safe to call multiple times; useful after loading custom themes.
func Init() {
	mu.Lock()
	t := defaultTheme
	mu.Unlock()
	Set(t)
}

// embedded parses the themes/*.json files shipped with the package
// (themes_gen.go holds the raw data).
func embedded() []*Theme {
	var out []*Theme
	for _, data := range embeddedThemes {
		parsed, err := ParseFile(data)
		if err != nil {
			continue
		}
		out = append(out, parsed...)
	}
	return out
}

func keyOf(name string) string {
	out := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out = append(out, c)
	}
	return string(out)
}
