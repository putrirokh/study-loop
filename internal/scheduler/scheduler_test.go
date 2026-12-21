package scheduler

import (
	"testing"
	"time"

	"github.com/putrirokh/study-loop/model"
)

func start() time.Time {
	return time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC) // a Monday
}

func TestGenerateOrdersByDeadlineThenPriority(t *testing.T) {
	tasks := []model.Task{
		{ID: 1, Deadline: "2027-01-10", Priority: 1, EstimateMinutes: 60},
		{ID: 2, Deadline: "2027-01-05", Priority: 3, EstimateMinutes: 60},
		{ID: 3, Deadline: "2027-01-05", Priority: 5, EstimateMinutes: 60}, // same deadline, higher priority
	}

	blocks, unplanned := Generate(Input{Tasks: tasks, Start: start(), Days: 7, DailyMinutes: 180})

	if len(unplanned) != 0 {
		t.Fatalf("expected everything planned, unplanned = %v", unplanned)
	}
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d: %+v", len(blocks), blocks)
	}
	// Day 1 must be filled in deadline-then-priority order: tasks 2 and
	// 3 share the earliest deadline, and among them the higher priority
	// (task 3, priority 5) goes first; task 1 has the latest deadline.
	want := []int{3, 2, 1}
	for i, id := range want {
		if blocks[i].TaskID != id {
			t.Fatalf("block %d scheduled task %d, want %d", i, blocks[i].TaskID, id)
		}
		if blocks[i].Date != "2027-01-04" {
			t.Fatalf("block %d on %s, want 2027-01-04", i, blocks[i].Date)
		}
	}
}

func TestGenerateNeverOverbooksADay(t *testing.T) {
	tasks := []model.Task{{ID: 1, Deadline: "2027-01-20", Priority: 1, EstimateMinutes: 300}}

	blocks, unplanned := Generate(Input{Tasks: tasks, Start: start(), Days: 7, DailyMinutes: 120})

	if len(unplanned) != 0 {
		t.Fatalf("expected full plan within horizon, unplanned = %v", unplanned)
	}
	total := 0
	wantMinutes := []int{120, 120, 60}
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d", len(blocks))
	}
	for i, want := range wantMinutes {
		if blocks[i].Minutes != want {
			t.Fatalf("block %d = %d minutes, want %d", i, blocks[i].Minutes, want)
		}
		total += blocks[i].Minutes
	}
	if total != 300 {
		t.Fatalf("total minutes = %d, want 300", total)
	}
}

func TestGenerateRespectsDeadlines(t *testing.T) {
	tasks := []model.Task{{ID: 1, Deadline: "2027-01-05", Priority: 1, EstimateMinutes: 200}}

	blocks, unplanned := Generate(Input{Tasks: tasks, Start: start(), Days: 14, DailyMinutes: 100})

	// Only Jan 4 and Jan 5 are before the deadline: 200 minutes fit
	// exactly, nothing unplanned.
	if len(unplanned) != 0 {
		t.Fatalf("expected fully planned before deadline, unplanned = %v", unplanned)
	}
	if len(blocks) != 2 || blocks[0].Date != "2027-01-04" || blocks[1].Date != "2027-01-05" {
		t.Fatalf("blocks = %+v", blocks)
	}

	// With a larger estimate the leftover is reported, not dropped.
	tasks[0].EstimateMinutes = 500
	blocks, unplanned = Generate(Input{Tasks: tasks, Start: start(), Days: 14, DailyMinutes: 100})
	if len(unplanned) != 1 || unplanned[0] != 1 {
		t.Fatalf("expected task 1 reported unplanned, got %v", unplanned)
	}
	if len(blocks) != 2 {
		t.Fatalf("expected only pre-deadline blocks, got %+v", blocks)
	}
}

func TestGenerateDefaultEstimateAndEmptyInput(t *testing.T) {
	blocks, unplanned := Generate(Input{Tasks: []model.Task{{ID: 7, Deadline: "2027-02-01"}}, Start: start(), Days: 5, DailyMinutes: 30})
	if len(blocks) != 2 || blocks[0].Minutes != 30 || blocks[1].Minutes != 30 {
		t.Fatalf("default estimate should give two 30-minute blocks, got %+v", blocks)
	}
	if len(unplanned) != 0 {
		t.Fatalf("unplanned = %v", unplanned)
	}

	blocks, unplanned = Generate(Input{Start: start(), Days: 5, DailyMinutes: 60})
	if blocks != nil || unplanned != nil {
		t.Fatalf("empty input should produce nothing, got %v / %v", blocks, unplanned)
	}
}

func TestGenerateZeroCapacity(t *testing.T) {
	tasks := []model.Task{{ID: 1, Deadline: "2027-02-01", Priority: 1}}
	_, unplanned := Generate(Input{Tasks: tasks, Start: start(), Days: 5, DailyMinutes: 0})
	if len(unplanned) != 1 {
		t.Fatalf("zero capacity should leave everything unplanned, got %v", unplanned)
	}
}
