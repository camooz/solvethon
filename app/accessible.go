package app

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"

	"solvethon/model"
	examstats "solvethon/stats"
	"solvethon/storage"
)

type accessibleAction int

const (
	actionNone accessibleAction = iota
	actionStartExam
	actionQuit
)

type accessibleResult struct {
	action accessibleAction
	exam   model.Exam
}

func RunAccessible(exams []model.Exam, sessions []model.Session, removedIDs []string) {
	removed := removedIDMap(removedIDs)
	for {
		choice, ok := accessibleTopMenu()
		if !ok {
			return
		}
		switch choice {
		case 1:
			result := accessibleStartTracking(exams)
			if result.action == actionQuit {
				return
			}
			if result.action != actionStartExam {
				continue
			}
			session := accessibleTimer(result.exam)
			if err := storage.SaveSession(session); err != nil {
				fmt.Println()
				fmt.Println("Warning: could not save session:", err)
			}
			return
		case 2:
			var running bool
			exams, running = accessibleManageExams(exams, removed)
			if !running {
				return
			}
		case 3:
			accessibleStatistics(exams, sessions, removed)
		}
	}
}

func accessibleTopMenu() (int, bool) {
	fmt.Println("solvethon: exam time tracker")
	fmt.Println("hey! please select your option:")
	fmt.Println("1) start tracking")
	fmt.Println("2) manage exams")
	fmt.Println("3) statistics")
	fmt.Println("q) Quit")
	for {
		text, ok := prompt("Choice: ")
		if !ok {
			return 0, false
		}
		if strings.EqualFold(text, "q") {
			return 0, false
		}
		switch text {
		case "1", "2", "3":
			choice, _ := strconv.Atoi(text)
			return choice, true
		}
		fmt.Println("Invalid choice.")
	}
}

func accessibleStartTracking(exams []model.Exam) accessibleResult {
	for {
		fmt.Println()
		fmt.Println("Start Tracking")
		fmt.Println("1) new exam")
		fmt.Println("2) select existing")
		fmt.Println("3) back")
		fmt.Println("q) Quit")
		text, ok := prompt("Choice: ")
		if !ok {
			return accessibleResult{action: actionQuit}
		}
		if strings.EqualFold(text, "q") {
			return accessibleResult{action: actionQuit}
		}
		switch text {
		case "1":
			created, ok := accessibleCreateExam(exams, nil)
			if !ok {
				return accessibleResult{action: actionNone}
			}
			exams = append(exams, created)
			saveAccessibleExams(exams)
			return accessibleResult{action: actionStartExam, exam: created}
		case "2":
			if len(exams) == 0 {
				fmt.Println("No exams saved yet.")
				continue
			}
			index := accessiblePickExam(exams, "Select an Exam")
			switch index {
			case -2:
				return accessibleResult{action: actionQuit}
			case -1:
				continue
			default:
				return accessibleResult{action: actionStartExam, exam: exams[index]}
			}
		case "3":
			return accessibleResult{action: actionNone}
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func accessibleManageExams(exams []model.Exam, removed map[string]struct{}) ([]model.Exam, bool) {
	for {
		fmt.Println()
		fmt.Println("Manage Exams")
		if len(exams) == 0 {
			fmt.Println("No exams saved yet.")
		}
		fmt.Println("1) update info")
		fmt.Println("2) remove exam")
		fmt.Println("3) back")
		fmt.Println("q) Quit")
		text, ok := prompt("Choice: ")
		if !ok || strings.EqualFold(text, "q") {
			return exams, false
		}
		switch text {
		case "1":
			if len(exams) == 0 {
				fmt.Println("No exams saved yet.")
				continue
			}
			index := accessiblePickExam(exams, "Update Which Exam?")
			switch index {
			case -2:
				return exams, false
			case -1:
				continue
			}
			updated, ok := accessibleCreateExam(exams, &exams[index])
			if !ok {
				continue
			}
			exams[index] = updated
			saveAccessibleExams(exams)
			fmt.Println("Updated", updated.Name+".")
		case "2":
			if len(exams) == 0 {
				fmt.Println("No exams saved yet.")
				continue
			}
			index := accessiblePickExam(exams, "Remove Which Exam?")
			switch index {
			case -2:
				return exams, false
			case -1:
				continue
			}
			confirm := accessibleConfirmRemove(exams[index])
			switch confirm {
			case -2:
				return exams, false
			case 1:
				exam := exams[index]
				exams = append(exams[:index], exams[index+1:]...)
				removed[exam.ID] = struct{}{}
				saveAccessibleRemoval(exams, removed)
				fmt.Println("Removed", exam.Name+". Historical sessions are hidden from statistics.")
			}
		case "3":
			return exams, true
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func accessibleStatistics(exams []model.Exam, sessions []model.Session, removed map[string]struct{}) {
	visible := visibleAccessibleSessions(sessions, removed)
	fmt.Println()
	fmt.Println("Statistics for")
	fmt.Println("1) All exams")
	for i, exam := range exams {
		fmt.Printf("%d) %s\n", i+2, exam.Name)
	}
	fmt.Println("b) Back")
	fmt.Println("q) Quit")
	for {
		text, ok := prompt("Choice: ")
		if !ok || strings.EqualFold(text, "q") {
			return
		}
		if strings.EqualFold(text, "b") {
			return
		}
		index, err := strconv.Atoi(text)
		if err != nil || index < 1 || index > len(exams)+1 {
			fmt.Println("Invalid choice.")
			continue
		}
		scopeID := ""
		if index > 1 {
			scopeID = exams[index-2].ID
		}
		fmt.Println()
		fmt.Println(renderStats(exams, examstats.Calculate(visible, scopeID), scopeID, true))
		fmt.Println()
		return
	}
}

func visibleAccessibleSessions(sessions []model.Session, removed map[string]struct{}) []model.Session {
	result := make([]model.Session, 0, len(sessions))
	for _, session := range sessions {
		if _, hidden := removed[session.ExamID]; hidden {
			continue
		}
		result = append(result, session)
	}
	return result
}

func accessiblePickExam(exams []model.Exam, title string) int {
	fmt.Println()
	fmt.Println(title)
	for i, exam := range exams {
		fmt.Printf("%d) %s - %d items, %s total\n", i+1, exam.Name, exam.ItemCount, model.FormatMenuDuration(exam.Duration))
	}
	fmt.Println("0) Back")
	fmt.Println("q) Quit")
	for {
		text, ok := prompt("Choice: ")
		if !ok {
			return -2
		}
		if strings.EqualFold(text, "q") {
			return -2
		}
		if text == "0" {
			return -1
		}
		index, err := strconv.Atoi(text)
		if err == nil && index >= 1 && index <= len(exams) {
			return index - 1
		}
		fmt.Println("Invalid choice.")
	}
}

func accessibleConfirmRemove(exam model.Exam) int {
	fmt.Printf("Remove %q? [y/N]: ", exam.Name)
	text, ok := prompt("")
	if !ok {
		return -2
	}
	if strings.EqualFold(text, "q") {
		return -2
	}
	if text == "" || strings.EqualFold(text, "n") || strings.EqualFold(text, "no") {
		return 0
	}
	if strings.EqualFold(text, "y") || strings.EqualFold(text, "yes") {
		return 1
	}
	fmt.Println("Invalid choice.")
	return 0
}

func accessibleCreateExam(exams []model.Exam, editing *model.Exam) (model.Exam, bool) {
	title := "New Exam"
	skipID := ""
	nameDefault, itemDefault, durationDefault := "", "", ""
	if editing != nil {
		title = "Update Exam"
		skipID = editing.ID
		nameDefault = editing.Name
		itemDefault = strconv.Itoa(editing.ItemCount)
		durationDefault = editing.Duration.String()
	}
	fmt.Println()
	fmt.Println(title)

	var name string
	for {
		value, ok := accessibleField("Name", nameDefault)
		if !ok {
			return model.Exam{}, false
		}
		name = value
		if msg := validateExamName(name, exams, skipID); msg != "" {
			fmt.Println(msg)
			nameDefault = name
			continue
		}
		break
	}

	var itemCount int
	for {
		value, ok := accessibleField("Number of items", itemDefault)
		if !ok {
			return model.Exam{}, false
		}
		count, msg := validateItemCount(value)
		if msg != "" {
			fmt.Println(msg)
			itemDefault = value
			continue
		}
		itemCount = count
		break
	}

	var duration time.Duration
	for {
		value, ok := accessibleField("Exam duration", durationDefault)
		if !ok {
			return model.Exam{}, false
		}
		parsed, msg := validateDuration(value)
		if msg != "" {
			fmt.Println(msg)
			durationDefault = value
			continue
		}
		duration = parsed
		break
	}

	if editing != nil {
		return model.Exam{
			ID:        editing.ID,
			Name:      name,
			ItemCount: itemCount,
			Duration:  duration,
			CreatedAt: editing.CreatedAt,
		}, true
	}
	id, err := model.NewExamID()
	if err != nil {
		fmt.Println(err)
		return model.Exam{}, false
	}
	return model.Exam{
		ID:        id,
		Name:      name,
		ItemCount: itemCount,
		Duration:  duration,
		CreatedAt: time.Now(),
	}, true
}

func accessibleField(label, defaultValue string) (string, bool) {
	for {
		promptLabel := label + ": "
		if defaultValue != "" {
			promptLabel = fmt.Sprintf("%s [%s]: ", label, defaultValue)
		}
		value, ok := prompt(promptLabel)
		if !ok {
			return "", false
		}
		value = strings.TrimSpace(value)
		if value == "" {
			value = defaultValue
		}
		if value == "" {
			fmt.Println(label + " is required")
			continue
		}
		return value, true
	}
}

func saveAccessibleExams(exams []model.Exam) {
	if err := storage.SaveExams(exams); err != nil {
		fmt.Println("Warning: could not save exam:", err)
	}
}

func saveAccessibleRemoval(exams []model.Exam, removed map[string]struct{}) {
	if err := storage.SaveExams(exams); err != nil {
		fmt.Println("Warning: could not save exam:", err)
		return
	}
	if err := storage.SaveRemovedExamIDs(removedIDList(removed)); err != nil {
		fmt.Println("Warning: could not save removed exam IDs:", err)
	}
}

func accessibleTimer(exam model.Exam) model.Session {
	state := newTimerState(exam)
	optimal := exam.Duration / time.Duration(exam.ItemCount)
	fmt.Println()
	fmt.Printf("Exam: %s (%d items, %s total)\n", exam.Name, exam.ItemCount, model.FormatDuration(exam.Duration))
	fmt.Println("SPACE: start exam / submit item | Enter: finish exam | q or Ctrl+C: quit")

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("Warning: could not enter raw mode:", err)
		return makeSession(exam, state.createdAt, nil, model.StatusAborted)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	buf := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			return makeSession(exam, state.start, state.items, model.StatusAborted)
		}
		switch buf[0] {
		case ' ':
			now := time.Now()
			if !state.running {
				state.start = now
				state.itemStart = now
				state.running = true
				fmt.Printf("\r\nExam started... Optimal: %s per item\r\n", model.FormatDuration(optimal))
				continue
			}
			split := now.Sub(state.itemStart)
			state.items = append(state.items, split)
			fmt.Printf("\r\nItem %d: %s (target %s, %s)\r\n", len(state.items), model.FormatDuration(split), model.FormatDuration(optimal), compareTime(split, optimal))
			state.itemStart = now
		case '\r', '\n':
			if state.running {
				session := makeSession(exam, state.start, state.items, model.StatusCompleted)
				if len(session.Items) > 0 {
					fmt.Printf("\r\nAverage: %s per question\r\n", model.FormatDuration(session.Average))
				}
				return session
			}
		case 'q', 0x03:
			return makeSession(exam, state.start, state.items, model.StatusAborted)
		}
	}
}

func prompt(label string) (string, bool) {
	fmt.Print(label)
	line, err := readLine()
	if err != nil {
		fmt.Println()
		return "", false
	}
	return line, true
}

func readLine() (string, error) {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", io.EOF
		}
		if buf[0] == '\n' {
			return strings.TrimSpace(string(line)), nil
		}
		if buf[0] != '\r' {
			line = append(line, buf[0])
		}
	}
}
