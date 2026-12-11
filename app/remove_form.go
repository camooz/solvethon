package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"solvethon/model"
)

type removeForm struct {
	form      *huh.Form
	examID    string
	confirmed bool
}

func newRemoveForm(exams []model.Exam, width int) *removeForm {
	f := &removeForm{}
	labels := examNames(exams)
	options := make([]huh.Option[string], 0, len(exams))
	for i, exam := range exams {
		options = append(options, huh.NewOption(labels[i], exam.ID))
		if i == 0 {
			f.examID = exam.ID
		}
	}
	f.form = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Remove which exam?").
				Options(options...).
				Value(&f.examID),
		),
		huh.NewGroup(
			huh.NewConfirm().
				TitleFunc(func() string {
					return fmt.Sprintf("Remove %q?", examNameByID(exams, f.examID))
				}, &f.examID).
				Description("Historical sessions will be hidden from statistics.").
				Affirmative("Remove").
				Negative("Cancel").
				Value(&f.confirmed),
		),
	).WithWidth(width).WithTheme(examFormTheme())
	return f
}

func examNameByID(exams []model.Exam, id string) string {
	for _, exam := range exams {
		if exam.ID == id {
			return exam.Name
		}
	}
	return ""
}

func (m *Model) openRemoveForm() tea.Cmd {
	m.notice = ""
	m.remove = newRemoveForm(m.exams, m.formWidth())
	m.screen = screenRemoveForm
	return m.remove.form.Init()
}

func (m *Model) closeRemoveForm() {
	m.remove = nil
	m.openManage()
}

func (m *Model) updateRemoveForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.Keystroke() == "esc" {
		m.closeRemoveForm()
		return m, nil
	}
	if _, ok := msg.(tea.WindowSizeMsg); ok {
		m.remove.form.WithWidth(m.formWidth())
	}
	form, cmd := m.remove.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.remove.form = f
	}
	switch m.remove.form.State {
	case huh.StateCompleted:
		return m.submitRemoveForm()
	case huh.StateAborted:
		m.closeRemoveForm()
	}
	return m, cmd
}

func (m *Model) submitRemoveForm() (tea.Model, tea.Cmd) {
	exam, found := m.examByID(m.remove.examID)
	confirmed := m.remove.confirmed
	m.remove = nil
	if !confirmed {
		m.notice = "Removal cancelled."
		m.openManage()
		return m, nil
	}
	if !found {
		m.openManage()
		return m, nil
	}
	return m.removeExam(exam)
}

func (m *Model) examByID(id string) (model.Exam, bool) {
	for _, exam := range m.exams {
		if exam.ID == id {
			return exam, true
		}
	}
	return model.Exam{}, false
}

func (m *Model) removeFormView() string {
	if m.remove == nil {
		return m.manageView()
	}
	return strings.Join([]string{
		titleStyle().Render("Remove Exam"),
		"",
		m.remove.form.View(),
		"",
		mutedStyle().Render("Esc back"),
	}, "\n")
}
