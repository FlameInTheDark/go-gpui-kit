package component

import (
	"time"

	"github.com/FlameInTheDark/go-gpui/gpui"
)

// animationFrameInterval is the delay between component-driven transition
// frames. The framework presents vsync-paced frames when a tick is posted.
const animationFrameInterval = 16 * time.Millisecond

// scheduleAnimationFrame keeps frames coming while a component-driven
// transition runs.
//
// A plain w.ScheduleFrame call made during paint only marks the current frame
// dirty; the window clears that flag when the frame ends, so the request is
// dropped and the animation freezes until some outside input wakes the window.
// The elements package schedules transitions through OnNextFrame plus a short
// delayed tick, which survives into the idle event loop; components that
// animate their own motion values need the same treatment. Hosts without
// UI-thread timers (headless tests) drive Draw themselves, so the tick is
// skipped there and the animation still advances on manual draws.
func scheduleAnimationFrame(w *gpui.Window) {
	w.OnNextFrame(func(*gpui.Window) {})
	if !w.CanScheduleTimers() {
		return
	}
	w.ScheduleAfter(animationFrameInterval, func(win *gpui.Window) {
		win.ScheduleFrame()
	})
}
