package app

import (
	tea "charm.land/bubbletea/v2"

	"solvethon/model"
	"solvethon/storage"
)

func (m *Model) removeExam(exam model.Exam) (tea.Model, tea.Cmd) {
	index := -1
	for i := range m.exams {
		if m.exams[i].ID == exam.ID {
			index = i
			break
		}
	}
	if index < 0 {
		m.openManage()
		return m, nil
	}
	m.exams = append(m.exams[:index], m.exams[index+1:]...)
	m.removedIDs[exam.ID] = struct{}{}
	m.examIndex = min(m.examIndex, max(0, len(m.exams)-1))
	m.notice = "Removed " + exam.Name + ". Historical sessions are hidden from statistics."
	m.openManage()
	return m, saveRemovalCmd(m.exams, m.removedIDSlice())
}

func saveRemovalCmd(exams []model.Exam, removedIDs []string) tea.Cmd {
	exams = append([]model.Exam(nil), exams...)
	removedIDs = append([]string(nil), removedIDs...)
	return func() tea.Msg {
		if err := storage.SaveExams(exams); err != nil {
			return savedMsg{kind: savedExams, err: err}
		}
		return savedMsg{kind: savedRemovedIDs, err: storage.SaveRemovedExamIDs(removedIDs)}
	}
}
