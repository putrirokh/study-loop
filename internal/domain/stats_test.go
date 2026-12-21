package domain

import (
	"testing"
	"time"

	"github.com/putrirokh/study-loop/model"
)

func TestComputeStats(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	yesterday := now.Add(-24 * time.Hour)
	tenDaysAgo := now.Add(-10 * 24 * time.Hour)

	tasks := []model.Task{
		{ID: 1, Status: StatusInProgress, Deadline: "2026-12-21", Priority: 2},                          // overdue
		{ID: 2, Status: StatusCompleted, Deadline: "2026-12-30", Priority: 1, CompletedAt: &yesterday},  // recent completion
		{ID: 3, Status: StatusInProgress, Deadline: "2026-12-25", Priority: 5},                          // on track
		{ID: 4, Status: StatusCompleted, Deadline: "2026-12-01", Priority: 1, CompletedAt: &tenDaysAgo}, // 30d completion
		{ID: 5, Status: StatusArchived, Deadline: "2026-01-01", Priority: 2},                            // overdue but archived
	}

	stats := ComputeStats(tasks, now)

	if stats.TotalTasks != 5 {
		t.Fatalf("TotalTasks = %d, want 5", stats.TotalTasks)
	}
	if stats.ByStatus[StatusInProgress] != 2 || stats.ByStatus[StatusCompleted] != 2 || stats.ByStatus[StatusArchived] != 1 {
		t.Fatalf("ByStatus = %v", stats.ByStatus)
	}
	if stats.Overdue != 1 { // only task 1: overdue and not completed/archived
		t.Fatalf("Overdue = %d, want 1", stats.Overdue)
	}
	if stats.CompletionRate7d != 20.0 { // 1 of 5 within 7 days
		t.Fatalf("CompletionRate7d = %v, want 20", stats.CompletionRate7d)
	}
	if stats.CompletionRate30d != 40.0 { // 2 of 5 within 30 days
		t.Fatalf("CompletionRate30d = %v, want 40", stats.CompletionRate30d)
	}
	if stats.PriorityDistribution[2] != 2 || stats.PriorityDistribution[1] != 2 || stats.PriorityDistribution[5] != 1 {
		t.Fatalf("PriorityDistribution = %v", stats.PriorityDistribution)
	}
}

func TestComputeStatsEmpty(t *testing.T) {
	stats := ComputeStats(nil, time.Now())
	if stats.TotalTasks != 0 || stats.ByStatus == nil || stats.PriorityDistribution == nil {
		t.Fatalf("empty stats = %+v, want zero values with initialized maps", stats)
	}
}
