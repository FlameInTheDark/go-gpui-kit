# Chart

Line / bar / pie / area.

Source: `component/chart.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#chart--line--bar--pie--area) · Example: [`examples/system_monitor/main.go`](../../examples/system_monitor/main.go)

## Usage

```go
cpuChart := component.NewChart(component.ChartArea, []component.ChartSeries{{Name: "CPU", Points: cpuPoints, Color: t.Red}}).
	FullWidth().Height(140).MaxValue(100).ShowGrid().ShowAxes()
```

## Features and API

- `type ChartType int` — `ChartLine`, `ChartBar`, `ChartPie`, `ChartArea`
- `type ChartPoint struct { Label string; Value float32 }`
- `type ChartSeries struct { Name string; Points []ChartPoint; Color gc.Hsla }` — unset `Color` cycles the theme's Chart1..Chart5 palette
- `NewChart(kind ChartType, series []ChartSeries) *Chart`
- Setters: `Width`, `Height`, `Padding`, `ShowGrid(bool...)`, `ShowAxes(bool...)`, `ShowLegend(bool...)`, `ShowValues(bool...)`, `MaxValue`, `GridLines(n)`

```go
chart := component.NewChart(component.ChartLine, []component.ChartSeries{
        {Name: "Revenue", Points: []component.ChartPoint{
                {Label: "Jan", Value: 12}, {Label: "Feb", Value: 18},
        }},
}).Width(340).Height(180).ShowLegend(true).ShowGrid(true)
```
