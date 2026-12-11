package app

import (
	"errors"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"solvethon/model"
)

type examForm struct {
	form     *huh.Form
	name     string
	items    string
	duration string
}

func newExamForm(exams []model.Exam, exam *model.Exam, width int) *examForm {
	f := &examForm{}
	skipID := ""
	if exam != nil {
		f.name = exam.Name
		f.items = strconv.Itoa(exam.ItemCount)
		f.duration = exam.Duration.String()
		skipID = exam.ID
	}
	f.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Name").
				Placeholder("e.g. Physics").
				CharLimit(80).
				Value(&f.name).
				Validate(func(input string) error {
					if msg := validateExamName(strings.TrimSpace(input), exams, skipID); msg != "" {
						return errors.New(msg)
					}
					return nil
				}),
			huh.NewInput().
				Title("Number of items").
				Placeholder("e.g. 20").
				CharLimit(12).
				Value(&f.items).
				Validate(func(input string) error {
					if _, msg := validateItemCount(strings.TrimSpace(input)); msg != "" {
						return errors.New(msg)
					}
					return nil
				}),
			huh.NewInput().
				Title("Exam duration").
				Placeholder("e.g. 90m, 1h30m, 45m30s").
				CharLimit(32).
				Value(&f.duration).
				Validate(func(input string) error {
					if _, msg := validateDuration(strings.TrimSpace(input)); msg != "" {
						return errors.New(msg)
					}
					return nil
				}),
		),
	).WithWidth(width).WithTheme(examFormTheme())
	return f
}

func (m *Model) openCreateForm(returnTo screen) tea.Cmd {
	m.formMode = formCreate
	m.formReturn = returnTo
	m.editingID = ""
	m.notice = ""
	m.form = newExamForm(m.exams, nil, m.formWidth())
	m.screen = screenExamForm
	return m.form.form.Init()
}

func (m *Model) openUpdateForm(exam model.Exam) tea.Cmd {
	m.formMode = formUpdate
	m.formReturn = screenManageExams
	m.editingID = exam.ID
	m.notice = ""
	m.form = newExamForm(m.exams, &exam, m.formWidth())
	m.screen = screenExamForm
	return m.form.form.Init()
}

func (m *Model) closeForm() {
	m.form = nil
	switch m.formReturn {
	case screenStartTracking:
		m.openStartTracking()
	default:
		m.openManage()
	}
}

func (m *Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.Keystroke() == "esc" {
		m.closeForm()
		return m, nil
	}
	if _, ok := msg.(tea.WindowSizeMsg); ok {
		m.form.form.WithWidth(m.formWidth())
	}
	form, cmd := m.form.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form.form = f
	}
	switch m.form.form.State {
	case huh.StateCompleted:
		return m.submitExamForm()
	case huh.StateAborted:
		m.closeForm()
	}
	return m, cmd
}

func (m *Model) submitExamForm() (tea.Model, tea.Cmd) {
	name := strings.TrimSpace(m.form.name)
	itemCount, duration, msg := validateExamValues(name, strings.TrimSpace(m.form.items), strings.TrimSpace(m.form.duration), m.exams, m.editingID)
	if msg != "" {
		m.notice = msg
		m.closeForm()
		return m, nil
	}

	if m.formMode == formUpdate {
		for i := range m.exams {
			if m.exams[i].ID != m.editingID {
				continue
			}
			m.exams[i].Name = name
			m.exams[i].ItemCount = itemCount
			m.exams[i].Duration = duration
			break
		}
		m.notice = "Updated " + name + "."
		m.openManage()
		return m, saveExamsCmd(m.exams)
	}

	id, err := model.NewExamID()
	if err != nil {
		m.notice = err.Error()
		m.closeForm()
		return m, nil
	}
	exam := model.Exam{
		ID:        id,
		Name:      name,
		ItemCount: itemCount,
		Duration:  duration,
		CreatedAt: time.Now(),
	}
	m.exams = append(m.exams, exam)
	m.startExam(exam)
	return m, saveExamsCmd(m.exams)
}

func validateExamValues(name, items, durationText string, exams []model.Exam, skipID string) (int, time.Duration, string) {
	if msg := validateExamName(name, exams, skipID); msg != "" {
		return 0, 0, msg
	}
	itemCount, msg := validateItemCount(items)
	if msg != "" {
		return 0, 0, msg
	}
	duration, msg := validateDuration(durationText)
	if msg != "" {
		return 0, 0, msg
	}
	return itemCount, duration, ""
}

func validateExamName(name string, exams []model.Exam, skipID string) string {
	if name == "" {
		return "Name is required"
	}
	for _, exam := range exams {
		if exam.ID == skipID {
			continue
		}
		if strings.EqualFold(exam.Name, name) {
			return "An exam named " + strconv.Quote(name) + " already exists"
		}
	}
	return ""
}

func validateItemCount(text string) (int, string) {
	count, err := strconv.Atoi(text)
	if err != nil || count <= 0 {
		return 0, "Number of items must be a positive integer"
	}
	return count, ""
}

func validateDuration(text string) (time.Duration, string) {
	duration, err := time.ParseDuration(text)
	if err != nil || duration <= 0 {
		return 0, "Exam duration must be a duration like 90m or 1h30m"
	}
	return duration, ""
}

func (m *Model) formView() string {
	title := "New Exam"
	if m.formMode == formUpdate {
		title = "Update Exam"
	}
	if m.form == nil {
		return titleStyle().Render(title)
	}
	return strings.Join([]string{
		titleStyle().Render(title),
		"",
		m.form.form.View(),
		"",
		mutedStyle().Render("Esc back"),
	}, "\n")
}
