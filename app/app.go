package app

import (
	"sort"
	"time"

	tea "charm.land/bubbletea/v2"

	"solvethon/model"
	"solvethon/storage"
)

type screen int

const (
	screenTopMenu screen = iota
	screenStartTracking
	screenExamPicker
	screenManageExams
	screenRemoveForm
	screenExamForm
	screenStatsScope
	screenStats
	screenTimer
	screenResult
)

type examPickMode int

const (
	pickStart examPickMode = iota
	pickUpdate
)

type formMode int

const (
	formCreate formMode = iota
	formUpdate
)

type tickMsg time.Time

type savedKind int

const (
	savedExams savedKind = iota
	savedSession
	savedRemovedIDs
)

type savedMsg struct {
	kind savedKind
	err  error
}

type Model struct {
	exams    []model.Exam
	sessions []model.Session
	screen   screen

	topIndex    int
	startIndex  int
	manageIndex int
	examIndex   int
	pickMode    examPickMode
	scopeIndex  int
	scopeID     string

	removedIDs map[string]struct{}

	form       *examForm
	remove     *removeForm
	formMode   formMode
	formReturn screen
	editingID  string

	timer  timerState
	result model.Session

	notice string
	width  int
	height int
}

func New(exams []model.Exam, sessions []model.Session, removedIDs []string) *Model {
	return &Model{
		exams:      exams,
		sessions:   sessions,
		screen:     screenTopMenu,
		removedIDs: removedIDMap(removedIDs),
	}
}

func removedIDMap(ids []string) map[string]struct{} {
	result := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		result[id] = struct{}{}
	}
	return result
}

func (m *Model) removedIDSlice() []string {
	return removedIDList(m.removedIDs)
}

func removedIDList(removed map[string]struct{}) []string {
	result := make([]string, 0, len(removed))
	for id := range removed {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

func (m *Model) visibleSessions() []model.Session {
	result := make([]model.Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		if _, removed := m.removedIDs[session.ExamID]; removed {
			continue
		}
		result = append(result, session)
	}
	return result
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case savedMsg:
		if msg.err != nil {
			action := "exam"
			switch msg.kind {
			case savedSession:
				action = "session"
			case savedRemovedIDs:
				action = "removed exam IDs"
			}
			m.notice = "Warning: could not save " + action + ": " + msg.err.Error()
		}
	case tickMsg:
		if m.screen == screenTimer && m.timer.running {
			return m, tickCmd()
		}
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	if m.screen == screenExamForm {
		return m.updateForm(msg)
	}
	if m.screen == screenRemoveForm {
		return m.updateRemoveForm(msg)
	}
	return m, nil
}

func (m *Model) View() tea.View {
	var content string
	switch m.screen {
	case screenTopMenu:
		content = m.topMenuView()
	case screenStartTracking:
		content = m.startTrackingView()
	case screenExamPicker:
		content = m.examPickerView()
	case screenManageExams:
		content = m.manageView()
	case screenRemoveForm:
		content = m.removeFormView()
	case screenExamForm:
		content = m.formView()
	case screenStatsScope:
		content = m.scopeView()
	case screenStats:
		content = m.statsView()
	case screenTimer:
		content = m.timerView()
	case screenResult:
		content = m.resultView()
	}
	if m.notice != "" && m.screen != screenResult {
		content += "\n\n" + mutedStyle().Render(m.notice)
	}
	view := tea.NewView(boxStyle(m.viewWidth()).Render(content))
	view.AltScreen = true
	return view
}

func (m *Model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.Keystroke()
	if key == "ctrl+c" {
		if m.screen == screenTimer {
			return m.updateTimerKey(key)
		}
		return m, tea.Quit
	}
	if key == "q" && m.screen != screenExamForm && m.screen != screenRemoveForm && m.screen != screenTimer {
		return m, tea.Quit
	}
	switch m.screen {
	case screenTopMenu:
		return m.updateTopMenuKey(key)
	case screenStartTracking:
		return m.updateStartTrackingKey(key)
	case screenExamPicker:
		return m.updateExamPickerKey(key)
	case screenManageExams:
		return m.updateManageKey(key)
	case screenRemoveForm:
		return m.updateRemoveForm(msg)
	case screenExamForm:
		return m.updateForm(msg)
	case screenStatsScope:
		return m.updateScopeKey(key)
	case screenStats:
		return m.updateStatsKey(key)
	case screenTimer:
		return m.updateTimerKey(key)
	case screenResult:
		return m.updateResultKey(key)
	}
	return m, nil
}

func (m *Model) openTopMenu() {
	m.screen = screenTopMenu
	m.topIndex = min(m.topIndex, 2)
}

func (m *Model) openStartTracking() {
	m.screen = screenStartTracking
	m.startIndex = min(m.startIndex, 2)
}

func (m *Model) openManage() {
	m.screen = screenManageExams
	m.manageIndex = min(m.manageIndex, 2)
}

func (m *Model) openExamPicker(mode examPickMode) {
	m.pickMode = mode
	m.examIndex = min(m.examIndex, max(0, len(m.exams)-1))
	m.screen = screenExamPicker
}

func (m *Model) closeExamPicker() {
	if m.pickMode == pickStart {
		m.openStartTracking()
		return
	}
	m.openManage()
}

func (m *Model) viewWidth() int {
	if m.width <= 0 {
		return 86
	}
	return min(m.width-4, 86)
}

func (m *Model) formWidth() int {
	return max(24, m.viewWidth()-2)
}

func (m *Model) viewHeight() int {
	if m.height <= 0 {
		return 24
	}
	return m.height - 6
}

func tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func saveExamsCmd(exams []model.Exam) tea.Cmd {
	exams = append([]model.Exam(nil), exams...)
	return func() tea.Msg {
		return savedMsg{kind: savedExams, err: storage.SaveExams(exams)}
	}
}

func saveSessionCmd(session model.Session) tea.Cmd {
	return func() tea.Msg {
		return savedMsg{kind: savedSession, err: storage.SaveSession(session)}
	}
}

func saveRemovedIDsCmd(ids []string) tea.Cmd {
	ids = append([]string(nil), ids...)
	return func() tea.Msg {
		return savedMsg{kind: savedRemovedIDs, err: storage.SaveRemovedExamIDs(ids)}
	}
}
