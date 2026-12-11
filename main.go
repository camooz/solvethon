package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"solvethon/app"
	"solvethon/model"
	"solvethon/storage"
)

func main() {
	exams, err := storage.LoadExams()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not load exams:", err)
		exams = []model.Exam{}
	}
	sessions, skipped, err := storage.LoadSessions()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not load sessions:", err)
		sessions = []model.Session{}
	}
	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "Warning: skipped %d invalid session record(s)\n", skipped)
	}
	removedIDs, err := storage.LoadRemovedExamIDs()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not load removed exam IDs:", err)
		removedIDs = []string{}
	}

	if os.Getenv("EXAM_TIMER_ACCESSIBLE") != "" {
		app.RunAccessible(exams, sessions, removedIDs)
		return
	}

	program := tea.NewProgram(app.New(exams, sessions, removedIDs))
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
