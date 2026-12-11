package app

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"solvethon/model"
)

type timerState struct {
	exam      model.Exam
	createdAt time.Time
	start     time.Time
	itemStart time.Time
	items     []time.Duration
	running   bool
}

func newTimerState(exam model.Exam) timerState {
	now := time.Now()
	return timerState{
		exam:      exam,
		createdAt: now,
		start:     now,
		itemStart: now,
	}
}

func (m *Model) startExam(exam model.Exam) {
	m.timer = newTimerState(exam)
	m.screen = screenTimer
	m.notice = ""
}

func (m *Model) updateTimerKey(key string) (tea.Model, tea.Cmd) {
	if key == " " {
		key = "space"
	}
	switch key {
	case "space":
		now := time.Now()
		if !m.timer.running {
			m.timer.start = now
			m.timer.itemStart = now
			m.timer.running = true
			return m, tickCmd()
		}
		m.timer.items = append(m.timer.items, now.Sub(m.timer.itemStart))
		m.timer.itemStart = now
	case "enter":
		if m.timer.running {
			return m.finishTimer(model.StatusCompleted)
		}
	case "q", "ctrl+c":
		return m.finishTimer(model.StatusAborted)
	}
	return m, nil
}

func (m *Model) finishTimer(status string) (tea.Model, tea.Cmd) {
	session := makeSession(m.timer.exam, m.timer.start, m.timer.items, status)
	m.timer.running = false
	m.result = session
	m.sessions = append(m.sessions, session)
	m.screen = screenResult
	m.notice = ""
	return m, saveSessionCmd(session)
}

func makeSession(exam model.Exam, start time.Time, items []time.Duration, status string) model.Session {
	now := time.Now()
	var total time.Duration
	for _, item := range items {
		total += item
	}
	var average time.Duration
	if len(items) > 0 {
		average = total / time.Duration(len(items))
	}
	return model.Session{
		StartedAt:    start,
		FinishedAt:   now,
		Status:       status,
		ExamID:       exam.ID,
		ItemCount:    exam.ItemCount,
		Duration:     exam.Duration,
		Optimal:      exam.Duration / time.Duration(exam.ItemCount),
		Items:        append([]time.Duration(nil), items...),
		TotalElapsed: now.Sub(start),
		Average:      average,
	}
}

func (m *Model) timerView() string {
	exam := m.timer.exam
	optimal := exam.Duration / time.Duration(exam.ItemCount)
	lines := []string{
		titleStyle().Render("Exam: " + exam.Name),
		"",
		fmt.Sprintf("%s %d items", labelStyle().Render("Length"), exam.ItemCount),
		fmt.Sprintf("%s %s", labelStyle().Render("Target"), valueStyle().Render(model.FormatDuration(optimal)+" per item")),
		fmt.Sprintf("%s %d/%d", labelStyle().Render("Submitted"), len(m.timer.items), exam.ItemCount),
		"",
	}
	if m.timer.running {
		current := time.Since(m.timer.itemStart)
		lines = append(lines, fmt.Sprintf("%s %s (%s)", labelStyle().Render("Current"), valueStyle().Render(model.FormatDuration(current)), compareTime(current, optimal)))
		lines = append(lines, fmt.Sprintf("%s %s", labelStyle().Render("Elapsed"), model.FormatDuration(time.Since(m.timer.start))))
	} else if len(m.timer.items) == 0 {
		lines = append(lines, mutedStyle().Render("Press SPACE to start"))
	} else {
		lines = append(lines, mutedStyle().Render("Press SPACE to submit the next item"))
	}
	lines = append(lines, "")
	if len(m.timer.items) > 0 {
		maxHistory := max(1, m.viewHeight()-13)
		start := 0
		if len(m.timer.items) > maxHistory {
			start = len(m.timer.items) - maxHistory
			lines = append(lines, mutedStyle().Render(fmt.Sprintf("... %d earlier items", start)))
		}
		for i, duration := range m.timer.items[start:] {
			lines = append(lines, fmt.Sprintf("Item %2d  %s  target %s  %s", start+i+1, model.FormatDuration(duration), model.FormatDuration(optimal), compareTime(duration, optimal)))
		}
	}
	lines = append(lines, "", mutedStyle().Render("SPACE start/submit   Enter finish   q/Ctrl+C abort"))
	return strings.Join(lines, "\n")
}
