package demo

import (
	"time"

	core "github.com/FlameInTheDark/go-gpui/gpui"
)

// frameInterval is the delay between frames for continuously animated
// examples. The platform presents vsync-paced frames when a tick is posted.
const frameInterval = 16 * time.Millisecond

// NextFrame keeps a continuously animated example drawing. Call it from the
// render function while the animation runs.
//
// Window.OnNextFrame called during a draw only marks the current frame dirty;
// the window clears that flag when the frame ends, so the request is dropped
// and the animation freezes until outside input wakes the window. The elements
// package schedules transitions through OnNextFrame plus a short delayed tick,
// which survives into the idle event loop; time-driven examples need the same
// treatment. Hosts without UI-thread timers (headless screenshot rendering)
// skip the tick and advance only when the host draws.
func NextFrame(w *core.Window) {
	w.OnNextFrame(func(*core.Window) {})
	if !w.CanScheduleTimers() {
		return
	}
	w.ScheduleAfter(frameInterval, func(win *core.Window) {
		win.ScheduleFrame()
	})
}
