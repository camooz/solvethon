package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) updateTopMenuKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up":
		m.topIndex = (m.topIndex - 1 + 3) % 3
	case "down":
		m.topIndex = (m.topIndex + 1) % 3
	case "enter":
		switch m.topIndex {
		case 0:
			m.openStartTracking()
		case 1:
			m.openManage()
		case 2:
			m.scopeIndex = 0
			m.scopeID = ""
			m.screen = screenStatsScope
		}
	}
	return m, nil
}

func (m *Model) updateStartTrackingKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up":
		m.startIndex = (m.startIndex - 1 + 3) % 3
	case "down":
		m.startIndex = (m.startIndex + 1) % 3
	case "esc", "shift+tab":
		m.openTopMenu()
	case "enter":
		switch m.startIndex {
		case 0:
			return m, m.openCreateForm(screenStartTracking)
		case 1:
			if len(m.exams) == 0 {
				m.notice = "No exams saved yet."
				return m, nil
			}
			m.openExamPicker(pickStart)
		case 2:
			m.openTopMenu()
		}
	}
	return m, nil
}

func (m *Model) updateManageKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up":
		m.manageIndex = (m.manageIndex - 1 + 3) % 3
	case "down":
		m.manageIndex = (m.manageIndex + 1) % 3
	case "esc", "shift+tab":
		m.openTopMenu()
	case "enter":
		switch m.manageIndex {
		case 0:
			if len(m.exams) == 0 {
				m.notice = "No exams saved yet."
				return m, nil
			}
			m.openExamPicker(pickUpdate)
		case 1:
			if len(m.exams) == 0 {
				m.notice = "No exams saved yet."
				return m, nil
			}
			return m, m.openRemoveForm()
		case 2:
			m.openTopMenu()
		}
	}
	return m, nil
}

func (m *Model) updateExamPickerKey(key string) (tea.Model, tea.Cmd) {
	options := len(m.exams) + 1
	switch key {
	case "up":
		m.examIndex = (m.examIndex - 1 + options) % options
	case "down":
		m.examIndex = (m.examIndex + 1) % options
	case "esc", "shift+tab":
		m.closeExamPicker()
	case "enter":
		if m.examIndex == len(m.exams) {
			m.closeExamPicker()
			return m, nil
		}
		exam := m.exams[m.examIndex]
		switch m.pickMode {
		case pickStart:
			m.startExam(exam)
		case pickUpdate:
			return m, m.openUpdateForm(exam)
		}
	}
	return m, nil
}

func (m *Model) topMenuView() string {
	lines := []string{
		titleStyle().Render("solvethon: exam time tracker"),
		"",
		"hey! please select your option:",
		"",
		m.itemRow(0, m.topIndex, "start tracking"),
		m.itemRow(1, m.topIndex, "manage exams"),
		m.itemRow(2, m.topIndex, "statistics"),
		"",
		mutedStyle().Render("↑/↓ navigate   Enter select   q quit"),
	}
	return strings.Join(lines, "\n")
}

func (m *Model) startTrackingView() string {
	lines := []string{titleStyle().Render("Start Tracking"), ""}
	for i, label := range []string{"new exam", "select existing"} {
		lines = append(lines, m.itemRow(i, m.startIndex, label))
	}
	lines = append(lines, "", mutedStyle().Render("↑/↓ navigate   Enter select   Esc back"))
	return strings.Join(lines, "\n")
}

func (m *Model) manageView() string {
	lines := []string{titleStyle().Render("Manage Exams"), ""}
	if len(m.exams) == 0 {
		lines = append(lines, mutedStyle().Render("No exams saved yet."), "")
	}
	for i, label := range []string{"update info", "remove exam", "back"} {
		lines = append(lines, m.itemRow(i, m.manageIndex, label))
	}
	lines = append(lines, "", mutedStyle().Render("↑/↓ navigate   Enter select   Esc back"))
	return strings.Join(lines, "\n")
}

func (m *Model) examPickerView() string {
	title := "Select an Exam"
	if m.pickMode == pickUpdate {
		title = "Update Which Exam?"
	}
	labels := append(examNames(m.exams), "back")
	lines := []string{titleStyle().Render(title), ""}
	for i, label := range labels {
		lines = append(lines, m.itemRow(i, m.examIndex, label))
	}
	lines = append(lines, "", mutedStyle().Render("↑/↓ navigate   Enter select   Esc back"))
	return strings.Join(lines, "\n")
}

func (m *Model) itemRow(index, selected int, label string) string {
	if index == selected {
		return selectedStyle().Render("> " + label)
	}
	return "  " + label
}
