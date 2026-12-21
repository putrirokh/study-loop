package domain

import (
	"time"

	"github.com/putrirokh/study-loop/model"
)

// ComputeStats derives the analytics payload from one user's tasks.
// Pure function: same tasks and clock in, same stats out. Deadlines are
// "YYYY-MM-DD" strings, so lexicographic comparison with today's date
// is exact ordering by day.
func ComputeStats(tasks []model.Task, now time.Time) model.TaskStats {
	stats := model.TaskStats{
		ByStatus:             map[string]int{},
		PriorityDistribution: map[int]int{},
	}

	today := now.Format("2006-01-02")
	var completed7, completed30 int

	for _, task := range tasks {
		stats.TotalTasks++
		stats.ByStatus[task.Status]++
		stats.PriorityDistribution[task.Priority]++

		if task.Deadline < today && task.Status != StatusCompleted && task.Status != StatusArchived {
			stats.Overdue++
		}

		if task.CompletedAt != nil {
			elapsed := now.Sub(*task.CompletedAt)
			if elapsed <= 7*24*time.Hour {
				completed7++
			}
			if elapsed <= 30*24*time.Hour {
				completed30++
			}
		}
	}

	if stats.TotalTasks > 0 {
		stats.CompletionRate7d = round1(float64(completed7) / float64(stats.TotalTasks) * 100)
		stats.CompletionRate30d = round1(float64(completed30) / float64(stats.TotalTasks) * 100)
	}

	return stats
}

func round1(f float64) float64 {
	return float64(int(f*10+0.5)) / 10
}
