package stats

import (
	"math"
	"sort"
	"time"

	"solvethon/model"
)

// Point is one completed session in chronological order.
type Point struct {
	FinishedAt time.Time
	Average    time.Duration
	Optimal    time.Duration
}

type Summary struct {
	Total       int
	Completed   int
	Last        *model.Session
	Best        *model.Session
	Trend       []time.Duration
	TrendLabel  string
	Mean        time.Duration
	StdDev      time.Duration
	OverPct     float64
	SlowestItem int
	Slowest     time.Duration
	Series      []Point
}

func Calculate(sessions []model.Session, examID string) Summary {
	var result Summary
	scoped := make([]model.Session, 0, len(sessions))
	for _, s := range sessions {
		if examID == "" || s.ExamID == examID {
			scoped = append(scoped, s)
		}
	}
	result.Total = len(scoped)

	completed := []model.Session{}
	scored := []model.Session{}
	for _, s := range scoped {
		if s.Status != model.StatusCompleted {
			continue
		}
		completed = append(completed, s)
		if len(s.Items) > 0 {
			scored = append(scored, s)
		}
	}
	result.Completed = len(completed)
	if len(scored) == 0 {
		return result
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].FinishedAt.Before(scored[j].FinishedAt)
	})

	result.Series = make([]Point, 0, len(scored))
	for _, s := range scored {
		result.Series = append(result.Series, Point{
			FinishedAt: s.FinishedAt,
			Average:    s.Average,
			Optimal:    s.Optimal,
		})
	}

	last := scored[len(scored)-1]
	result.Last = &last
	best := scored[0]
	for _, s := range scored[1:] {
		if s.Average < best.Average {
			best = s
		}
	}
	result.Best = &best

	start := len(scored) - 5
	if start < 0 {
		start = 0
	}
	for _, s := range scored[start:] {
		result.Trend = append(result.Trend, s.Average)
	}
	if len(result.Trend) > 1 {
		delta := result.Trend[len(result.Trend)-1] - result.Trend[0]
		switch {
		case delta < 0:
			result.TrendLabel = "faster"
		case delta > 0:
			result.TrendLabel = "slower"
		default:
			result.TrendLabel = "steady"
		}
	} else {
		result.TrendLabel = "need 2+ sessions"
	}

	var sum float64
	for _, s := range scored {
		sum += float64(s.Average)
	}
	mean := sum / float64(len(scored))
	result.Mean = time.Duration(mean)
	if len(scored) > 1 {
		var variance float64
		for _, s := range scored {
			d := float64(s.Average) - mean
			variance += d * d
		}
		result.StdDev = time.Duration(math.Sqrt(variance / float64(len(scored))))
	}

	totalItems, over := 0, 0
	for _, s := range scored {
		for i, item := range s.Items {
			totalItems++
			if item > s.Optimal {
				over++
			}
			if item > result.Slowest {
				result.Slowest = item
				result.SlowestItem = i + 1
			}
		}
	}
	if totalItems > 0 {
		result.OverPct = 100 * float64(over) / float64(totalItems)
	}
	return result
}
