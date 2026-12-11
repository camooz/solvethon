package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"solvethon/model"
)

func DataDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" || !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "solvethon"), nil
}

func LoadExams() ([]model.Exam, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "exams.json"))
	if os.IsNotExist(err) {
		return []model.Exam{}, nil
	}
	if err != nil {
		return nil, err
	}
	var exams []model.Exam
	if err := json.Unmarshal(data, &exams); err != nil {
		return nil, err
	}
	if exams == nil {
		exams = []model.Exam{}
	}
	return exams, nil
}

func SaveExams(exams []model.Exam) error {
	dir, err := DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(exams, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "exams.json"), append(data, '\n'), 0o600)
}

func LoadRemovedExamIDs() ([]string, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "removed_exam_ids.json"))
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []string{}
	}
	return ids, nil
}

func SaveRemovedExamIDs(ids []string) error {
	dir, err := DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	unique := make(map[string]struct{}, len(ids))
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := unique[id]; ok {
			continue
		}
		unique[id] = struct{}{}
		result = append(result, id)
	}
	sort.Strings(result)
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "removed_exam_ids.json"), append(data, '\n'), 0o600)
}

func LoadSessions() ([]model.Session, int, error) {
	dir, err := DataDir()
	if err != nil {
		return nil, 0, err
	}
	file, err := os.Open(filepath.Join(dir, "sessions.jsonl"))
	if os.IsNotExist(err) {
		return []model.Session{}, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	var sessions []model.Session
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	skipped := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var s model.Session
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			skipped++
			continue
		}
		sessions = append(sessions, s)
	}
	if err := scanner.Err(); err != nil {
		return nil, skipped, err
	}
	return sessions, skipped, nil
}

func SaveSession(s model.Session) error {
	dir, err := DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, "sessions.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(s)
}
