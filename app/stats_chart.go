package app

import (
	"math"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"

	"solvethon/model"
	examstats "solvethon/stats"
)

const minPaceChartHeight = 4

// paceChart renders average time per question over completed sessions, with
// each session's target drawn as a second line.
func paceChart(summary examstats.Summary, width, height int) string {
	points := summary.Series
	if len(points) == 0 || width < 30 || height < minPaceChartHeight {
		return ""
	}

	maxSeconds := 0.0
	for _, point := range points {
		maxSeconds = math.Max(maxSeconds, point.Average.Seconds())
		maxSeconds = math.Max(maxSeconds, point.Optimal.Seconds())
	}
	if maxSeconds <= 0 {
		maxSeconds = 1
	}

	multiYear := points[0].FinishedAt.Year() != points[len(points)-1].FinishedAt.Year()
	xStep := 9
	if multiYear {
		xStep = 12
	}

	avgStyle := lipgloss.NewStyle().Foreground(colorAccent)
	targetStyle := lipgloss.NewStyle().Foreground(colorMuted)

	chart := linechart.New(
		width, height,
		0, float64(max(1, len(points)-1)),
		0, maxSeconds*1.1,
		linechart.WithXYSteps(xStep, 2),
		linechart.WithXLabelFormatter(paceXLabel(points, multiYear)),
		linechart.WithYLabelFormatter(paceYLabel),
		linechart.WithStyles(mutedStyle(), mutedStyle(), avgStyle),
	)
	chart.DrawXYAxisAndLabel()

	averages := make([]canvas.Float64Point, len(points))
	targets := make([]canvas.Float64Point, len(points))
	for i, point := range points {
		averages[i] = canvas.Float64Point{X: float64(i), Y: point.Average.Seconds()}
		targets[i] = canvas.Float64Point{X: float64(i), Y: point.Optimal.Seconds()}
	}

	for i := 1; i < len(points); i++ {
		chart.DrawBrailleLineWithStyle(targets[i-1], targets[i], targetStyle)
	}
	for i := 1; i < len(points); i++ {
		chart.DrawBrailleLineWithStyle(averages[i-1], averages[i], avgStyle)
	}
	if len(points) == 1 {
		chart.DrawBrailleCircleWithStyle(targets[0], 0.8, targetStyle)
		chart.DrawBrailleCircleWithStyle(averages[0], 0.8, avgStyle)
	}
	return chart.View()
}

func paceXLabel(points []examstats.Point, multiYear bool) linechart.LabelFormatter {
	return func(_ int, value float64) string {
		index := int(math.Round(value))
		index = min(max(index, 0), len(points)-1)
		finished := points[index].FinishedAt
		if multiYear {
			return finished.Format("Jan 02 '06")
		}
		return finished.Format("Jan 02")
	}
}

func paceYLabel(_ int, value float64) string {
	seconds := math.Max(0, math.Round(value))
	return model.FormatDuration(time.Duration(seconds) * time.Second)
}

func paceChartLegend() string {
	average := lipgloss.NewStyle().Foreground(colorAccent).Render("● average/question")
	target := mutedStyle().Render("● target")
	return average + "   " + target
}
