package model

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

const (
	StatusCompleted = "completed"
	StatusAborted   = "aborted"
)

type Exam struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	ItemCount int           `json:"item_count"`
	Duration  time.Duration `json:"duration_ns"`
	CreatedAt time.Time     `json:"created_at"`
}

type Session struct {
	StartedAt    time.Time       `json:"started_at"`
	FinishedAt   time.Time       `json:"finished_at"`
	Status       string          `json:"status"`
	ExamID       string          `json:"exam_id"`
	ItemCount    int             `json:"item_count"`
	Duration     time.Duration   `json:"exam_duration_ns"`
	Optimal      time.Duration   `json:"optimal_per_item_ns"`
	Items        []time.Duration `json:"items_ns"`
	TotalElapsed time.Duration   `json:"total_elapsed_ns"`
	Average      time.Duration   `json:"average_ns"`
}

func NewExamID() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "exam_" + hex.EncodeToString(buf), nil
}
