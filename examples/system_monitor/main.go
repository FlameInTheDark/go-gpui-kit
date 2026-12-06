// Command system_monitor is a live system
// monitor: CPU/memory charts and a process-like table.
package main

import (
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/examples/internal/demo"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

type example struct {
	tabs    *component.Tabs
	last    time.Time
	tick    int
	cpuHist []float32
	memHist []float32
}

// historyLen is the number of 500ms samples shown per chart.
const historyLen = 40

// cpuAt synthesizes a smooth, bounded CPU percentage for a tick (one tick is
// 500ms). The standard library sine is used — a truncated Taylor series
// diverges for phases beyond ~3 radians and produced spikes of several
// hundred percent in earlier versions of this demo.
func cpuAt(tick int) float32 {
	t := float64(tick) * 0.5
	v := 46 + 18*math.Sin(t*0.9) + 10*math.Sin(t*2.3+1.7)
	if v < 2 {
		v = 2
	}
	if v > 98 {
		v = 98
	}
	return float32(v)
}

func clampPercent(v float32) float32 {
	if v < 1 {
		return 1
	}
	if v > 99 {
		return 99
	}
	return v
}

// pushSample appends v to a scrolling history, dropping the oldest samples
// beyond historyLen so the chart scrolls instead of rescaling.
func pushSample(hist []float32, v float32) []float32 {
	hist = append(hist, v)
	if len(hist) > historyLen {
		hist = hist[len(hist)-historyLen:]
	}
	return hist
}

func formatBytes(b uint64) string {
	const (
		kb = 1024
		mb = kb * 1024
		gb = mb * 1024
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.1f GB", float64(b)/gb)
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/mb)
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func chart(title string, value float32, points []component.ChartPoint, c gpui.Element) gpui.Element {
	box := elements.NewDiv().FlexCol().MinH(demo.Len(170)).Flex1().Gap_2()
	box.Child(elements.NewDiv().Flex().JustifyBetween().P_3().Children(
		component.NewLabel(title),
		component.NewLabel(fmt.Sprintf("%.1f%%", value)).Muted(),
	))
	box.Child(c)
	return box
}

func main() {
	e := &example{}
	e.tabs = component.NewTabs([]component.Tab{
		{ID: "system", Label: "System"},
		{ID: "processes", Label: "Processes"},
	}).ActiveID("system").Variant(component.TabsLine).
		OnChange(func(_ string, w *gpui.Window) { w.Refresh() })

	demo.Run("System Monitor", 1000, 720, func(w *gpui.Window) gpui.Element {
		t := theme.Active(w)
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)
		memPercent := float32(0)
		if mem.Sys > 0 {
			memPercent = float32(mem.Alloc) / float32(mem.Sys) * 100
		}

		now := time.Now()
		if e.last.IsZero() || now.Sub(e.last) >= 500*time.Millisecond {
			e.last = now
			e.tick++
			if len(e.cpuHist) == 0 {
				// Prefill one window of history so the charts start full:
				// CPU synthesized backwards from now, memory anchored on
				// the current reading with a gentle drift.
				for i := historyLen - 1; i >= 0; i-- {
					e.cpuHist = pushSample(e.cpuHist, cpuAt(e.tick-i))
					mem := clampPercent(memPercent + 3*float32(math.Sin(float64(e.tick-i)*0.4)))
					e.memHist = pushSample(e.memHist, mem)
				}
			} else {
				e.cpuHist = pushSample(e.cpuHist, cpuAt(e.tick))
				e.memHist = pushSample(e.memHist, clampPercent(memPercent))
			}
		}
		demo.NextFrame(w)

		cpuPoints := make([]component.ChartPoint, 0, len(e.cpuHist))
		for i, v := range e.cpuHist {
			cpuPoints = append(cpuPoints, component.ChartPoint{Label: fmt.Sprintf("%d", i), Value: v})
		}
		memPoints := make([]component.ChartPoint, 0, len(e.memHist))
		for i, v := range e.memHist {
			memPoints = append(memPoints, component.ChartPoint{Label: fmt.Sprintf("%d", i), Value: v})
		}
		// MaxValue pins the 0..100 percent scale: with auto-scaling every
		// new peak rescales the whole graph, which reads as resizing
		// jitter on a live monitor.
		cpuChart := component.NewChart(component.ChartArea, []component.ChartSeries{{Name: "CPU", Points: cpuPoints, Color: t.Red}}).
			FullWidth().Height(140).MaxValue(100).ShowGrid().ShowAxes()
		memChart := component.NewChart(component.ChartArea, []component.ChartSeries{{Name: "Memory", Points: memPoints, Color: t.Blue}}).
			FullWidth().Height(140).MaxValue(100).ShowGrid().ShowAxes()

		system := elements.NewDiv().FlexCol().Gap_4().P_3().Children(
			chart("CPU Usage", e.cpuHist[len(e.cpuHist)-1], cpuPoints, cpuChart),
			chart("Memory Usage", e.memHist[len(e.memHist)-1], memPoints, memChart),
			elements.NewDiv().Flex().Gap_4().Children(
				component.NewLabel(fmt.Sprintf("Heap: %s", formatBytes(mem.Alloc))).Muted(),
				component.NewLabel(fmt.Sprintf("Goroutines: %d", runtime.NumGoroutine())).Muted(),
			),
		)

		procCols := []component.TableColumn{
			{ID: "pid", Header: "PID", Width: 80},
			{ID: "name", Header: "Name", Width: 380},
			{ID: "cpu", Header: "CPU %", Width: 100, Align: "right"},
			{ID: "memory", Header: "Memory", Width: 120, Align: "right"},
		}
		var procRows []component.TableRow
		for i := 0; i < 12; i++ {
			procRows = append(procRows, component.TableRow{
				ID: fmt.Sprintf("p-%d", i),
				Cells: map[string]string{
					"pid":    fmt.Sprintf("%d", 1000+i),
					"name":   []string{"go-runtime", "render-loop", "asset-cache", "theme", "input", "network"}[i%6],
					"cpu":    fmt.Sprintf("%.1f", float32(3+i*2)),
					"memory": formatBytes(uint64(2+i) * 1024 * 1024),
				},
			})
		}
		processes := component.NewTable(procCols, procRows).ZebraStripes().Bordered().Height(430)

		var content gpui.Element = system
		if e.tabs.Active() == "processes" {
			content = processes
		}
		page := elements.NewDiv().FlexCol().Size_Full().P_3().Gap_3()
		page.Child(e.tabs)
		page.Child(content)
		return demo.WindowPage(w, page)
	})
}
