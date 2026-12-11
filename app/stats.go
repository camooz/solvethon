package app

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	examstats "solvethon/stats"

	"solvethon/model"
)

func (m *Model) updateScopeKey(key string) (tea.Model, tea.Cmd) {
	options := len(m.exams) + 1
	switch key {
	case "up":
		m.scopeIndex = (m.scopeIndex - 1 + options) % options
	case "down":
		m.scopeIndex = (m.scopeIndex + 1) % options
	case "enter":
		m.scopeID = m.examIDForScope()
		m.screen = screenStats
	case "esc", "shift+tab":
		m.openTopMenu()
	}
	return m, nil
}

func (m *Model) updateStatsKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", "esc":
		m.openTopMenu()
	case "shift+tab":
		m.screen = screenStatsScope
	}
	return m, nil
}

func (m *Model) examIDForScope() string {
	if m.scopeIndex == 0 {
		return ""
	}
	return m.exams[m.scopeIndex-1].ID
}

func (m *Model) scopeView() string {
	lines := []string{
		titleStyle().Render("Statistics For"),
		"",
	}
	labels := append([]string{"All exams"}, examNames(m.exams)...)
	for i, label := range labels {
		prefix := "  "
		text := label
		if i == m.scopeIndex {
			prefix = "> "
			text = selectedStyle().Render(label)
		}
		lines = append(lines, prefix+text)
	}
	lines = append(lines, "", mutedStyle().Render("↑/↓ navigate   Enter continue   Shift+Tab back"))
	return strings.Join(lines, "\n")
}

func (m *Model) statsView() string {
	summary := examstats.Calculate(m.visibleSessions(), m.scopeID)
	lines := []string{
		renderStats(m.exams, summary, m.scopeID, false),
	}
	if chart := m.paceChartView(summary); chart != "" {
		lines = append(lines,
			"",
			mutedStyle().Render("Average per question over time")+"   "+paceChartLegend(),
			chart,
		)
	}
	lines = append(lines, "", mutedStyle().Render("Enter menu   Shift+Tab scope"))
	return strings.Join(lines, "\n")
}

func (m *Model) paceChartView(summary examstats.Summary) string {
	height := min(m.viewHeight()-12, 14)
	if height < minPaceChartHeight {
		return ""
	}
	return paceChart(summary, m.viewWidth()-6, height)
}

func examNames(exams []model.Exam) []string {
	names := make([]string, 0, len(exams))
	for _, exam := range exams {
		names = append(names, fmt.Sprintf("%s - %d items, %s total", exam.Name, exam.ItemCount, model.FormatMenuDuration(exam.Duration)))
	}
	return names
}

func renderStats(exams []model.Exam, summary examstats.Summary, examID string, accessible bool) string {
	name := "All exams"
	for _, exam := range exams {
		if exam.ID == examID {
			name = exam.Name
			break
		}
	}

	lastValue := "no completed sessions yet"
	if summary.Last != nil {
		comparison := compareTime(summary.Last.Average, summary.Last.Optimal)
		lastValue = fmt.Sprintf("%s per question (%s), %d items, %s", model.FormatDuration(summary.Last.Average), comparison, len(summary.Last.Items), summary.Last.FinishedAt.Format("2006-01-02"))
	}

	bestValue := "no completed sessions yet"
	if summary.Best != nil {
		bestValue = fmt.Sprintf("%s per question, %s", model.FormatDuration(summary.Best.Average), summary.Best.FinishedAt.Format("2006-01-02"))
	}

	trendParts := make([]string, 0, len(summary.Trend))
	for _, duration := range summary.Trend {
		trendParts = append(trendParts, model.FormatDuration(duration))
	}
	trendValue := "no completed sessions yet"
	if len(trendParts) > 0 {
		arrow := " → "
		if accessible {
			arrow = " -> "
		}
		trendValue = strings.Join(trendParts, arrow) + " (" + summary.TrendLabel + ")"
	}

	consistencyValue := "need 2+ sessions"
	if summary.Completed > 0 && summary.Mean > 0 {
		consistencyValue = fmt.Sprintf("%s ± %s (mean ± std dev)", model.FormatDuration(summary.Mean), model.FormatDuration(summary.StdDev))
	}

	paceValue := "no submitted items yet"
	if summary.Slowest > 0 {
		paceValue = fmt.Sprintf("%.0f%% of items over target, slowest item #%d at %s", summary.OverPct, summary.SlowestItem, model.FormatDuration(summary.Slowest))
	}

	if accessible {
		return strings.Join([]string{
			"Statistics - " + name,
			fmt.Sprintf("Completion: %d/%d sessions completed", summary.Completed, summary.Total),
			"Last session: " + lastValue,
			"Personal best: " + bestValue,
			"Trend: " + trendValue,
			"Consistency: " + consistencyValue,
			"Pace: " + paceValue,
		}, "\n")
	}

	lines := []string{
		titleStyle().Render("Statistics - " + name),
		"",
		fmt.Sprintf("%s %d/%d sessions completed", labelStyle().Render("Completion"), summary.Completed, summary.Total),
		fmt.Sprintf("%s %s", labelStyle().Render("Last session"), valueStyle().Render(lastValue)),
		fmt.Sprintf("%s %s", labelStyle().Render("Personal best"), valueStyle().Render(bestValue)),
		fmt.Sprintf("%s %s", labelStyle().Render("Trend"), valueStyle().Render(trendValue)),
		fmt.Sprintf("%s %s", labelStyle().Render("Consistency"), valueStyle().Render(consistencyValue)),
		fmt.Sprintf("%s %s", labelStyle().Render("Pace"), valueStyle().Render(paceValue)),
	}
	return strings.Join(lines, "\n")
}

func compareTime(value, target time.Duration) string {
	delta := value - target
	switch {
	case delta < 0:
		return model.FormatDuration(-delta) + " under"
	case delta > 0:
		return model.FormatDuration(delta) + " over"
	default:
		return "on target"
	}
}
