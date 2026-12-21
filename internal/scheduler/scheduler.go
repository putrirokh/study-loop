// Package scheduler distributes study time across a horizon of days.
// It is a pure function: tasks and capacity in, study blocks out —
// no HTTP, no storage, fully unit-testable (see ADR-0007).
package scheduler

import (
	"sort"
	"time"

	"github.com/putrirokh/study-loop/model"
)

// DefaultEstimateMinutes is used when a task does not declare one.
const DefaultEstimateMinutes = 60

type Input struct {
	Tasks        []model.Task // unfinished tasks of one user
	Start        time.Time    // first schedulable day
	Days         int          // horizon length
	DailyMinutes int          // study capacity per day
}

// Generate allocates study blocks greedily:
//
//  1. tasks are ordered by deadline (earliest first), higher priority
//     as tiebreaker;
//  2. each day gets at most DailyMinutes of blocks;
//  3. nothing is scheduled after a task's deadline;
//  4. whatever does not fit is reported as unplanned, never silently
//     dropped.
//
// Blocks are returned in day order. The input slice is not modified.
func Generate(in Input) ([]model.StudyBlock, []int) {
	tasks := make([]model.Task, len(in.Tasks))
	copy(tasks, in.Tasks)

	sort.SliceStable(tasks, func(i, j int) bool {
		if tasks[i].Deadline != tasks[j].Deadline {
			return tasks[i].Deadline < tasks[j].Deadline
		}
		return tasks[i].Priority > tasks[j].Priority
	})

	remaining := make(map[int]int, len(tasks))
	for _, t := range tasks {
		est := t.EstimateMinutes
		if est <= 0 {
			est = DefaultEstimateMinutes
		}
		remaining[t.ID] = est
	}

	var blocks []model.StudyBlock
	for day := 0; day < in.Days; day++ {
		date := in.Start.AddDate(0, 0, day).Format("2006-01-02")
		capacity := in.DailyMinutes

		for _, t := range tasks {
			if capacity <= 0 {
				break // day is full
			}
			if remaining[t.ID] <= 0 {
				continue // task fully planned
			}
			if t.Deadline != "" && t.Deadline < date {
				continue // deadline already passed for this day
			}
			minutes := capacity
			if remaining[t.ID] < minutes {
				minutes = remaining[t.ID]
			}
			blocks = append(blocks, model.StudyBlock{
				TaskID:  t.ID,
				Date:    date,
				Minutes: minutes,
			})
			remaining[t.ID] -= minutes
			capacity -= minutes
		}
	}

	var unplanned []int
	for _, t := range tasks {
		if remaining[t.ID] > 0 {
			unplanned = append(unplanned, t.ID)
		}
	}

	return blocks, unplanned
}
