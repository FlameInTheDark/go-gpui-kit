# Plot

Scatter plot.

Source: `component/plot.go` · Full API: [COMPONENTS.md](../COMPONENTS.md#plot--scatter-plot) · Example: [`component/data_test.go`](../../component/data_test.go)

## Usage

```go
plot := kit.NewPlot().Points([]kit.ChartPoint{
	{Label: "a", Value: 1}, {Label: "b", Value: 3}, {Label: "c", Value: 2},
}).ShowGrid().ShowAxes()
```

## Features and API

- `NewPlot() *Plot` — `Points([]ChartPoint)`, `XRange(min, max)`, `YRange(min, max)`, `PointSize(v)`, `Color(c)`, `ShowGrid(bool...)`, `ShowAxes(bool...)`, `Width`, `Height`
