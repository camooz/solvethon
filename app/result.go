package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"solvethon/model"
)

func (m *Model) updateResultKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", "esc":
		m.openTopMenu()
	}
	return m, nil
}

func (m *Model) resultView() string {
	session := m.result
	title := "Session Aborted"
	if session.Status == model.StatusCompleted {
		title = "Session Complete"
	}
	average := "no submitted items"
	if len(session.Items) > 0 {
		average = model.FormatDuration(session.Average) + " per question"
	}
	lines := []string{
		titleStyle().Render(title),
		"",
		fmt.Sprintf("%s %s", labelStyle().Render("Exam"), m.timer.exam.Name),
		fmt.Sprintf("%s %s", labelStyle().Render("Status"), session.Status),
		fmt.Sprintf("%s %d/%d", labelStyle().Render("Items"), len(session.Items), session.ItemCount),
		fmt.Sprintf("%s %s", labelStyle().Render("Average"), valueStyle().Render(average)),
		fmt.Sprintf("%s %s", labelStyle().Render("Elapsed"), model.FormatDuration(session.TotalElapsed)),
	}
	if m.notice != "" {
		lines = append(lines, "", errorStyle().Render(m.notice))
	}
	lines = append(lines, "", mutedStyle().Render("Enter menu"))
	return strings.Join(lines, "\n")
}
