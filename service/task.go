package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/putrirokh/study-loop/db/filebased"
	"github.com/putrirokh/study-loop/internal/domain"
	"github.com/putrirokh/study-loop/internal/events"
	"github.com/putrirokh/study-loop/internal/scheduler"
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
)

// ErrTaskNotFound is returned when a task ID does not exist. Handlers map
// it to 404 instead of leaking storage details.
var ErrTaskNotFound = errors.New("task not found")

type TaskService interface {
	Store(task *model.Task) error
	Update(userID int, task *model.Task) error
	Delete(userID int, id int) error
	GetByID(id int) (*model.Task, error)
	GetList(userID int) ([]model.Task, error)
	GetTaskCategory(categoryID int, userID int) ([]model.TaskCategory, error)
	GetStats(userID int) (model.TaskStats, error)
	GeneratePlanner(userID int, req model.PlannerRequest) (model.PlannerResponse, error)
	ListStudyBlocks(userID int) ([]model.StudyBlock, error)
}

type taskService struct {
	taskRepository repo.TaskRepository
	activity       ActivityService
	hub            *events.Hub // nil-safe: nil simply means no live updates
}

func NewTaskService(taskRepository repo.TaskRepository, activity ActivityService, hub *events.Hub) *taskService {
	return &taskService{taskRepository, activity, hub}
}

// notify tells live-update subscribers that task data changed.
func (s *taskService) notify() {
	if s.hub != nil {
		s.hub.Publish(events.Event{Type: "refresh"})
	}
}

// logActivity records an audit entry; a logging failure never fails the
// mutation it describes.
func (s *taskService) logActivity(userID, entityID int, action, entity string, detail interface{}) {
	if s.activity == nil {
		return
	}
	entry := model.ActivityLog{
		UserID:   userID,
		Entity:   entity,
		EntityID: entityID,
		Action:   action,
		Detail:   snapshot(detail),
	}
	_ = s.activity.Append(entry)
}

// snapshot renders the new state of an entity as JSON for the audit log.
func snapshot(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

func (c *taskService) Store(task *model.Task) error {
	// Defensive default: a task must never reach the database without a
	// status. Handlers normalize their own input; this covers every
	// caller (ADR-0006).
	if task.Status == "" {
		task.Status = domain.StatusTodo
	}

	err := c.taskRepository.Store(task)
	if err != nil {
		return err
	}

	c.logActivity(task.UserID, task.ID, "created", "task", task)
	c.notify()
	return nil
}

func (s *taskService) Update(userID int, task *model.Task) error {
	err := s.taskRepository.Update(task)
	if err != nil {
		return err
	}

	s.logActivity(userID, task.ID, "updated", "task", task)
	s.notify()
	return nil
}

func (s *taskService) Delete(userID int, id int) error {
	err := s.taskRepository.Delete(id)
	if err != nil {
		return err
	}

	s.logActivity(userID, id, "deleted", "task", nil)
	s.notify()
	return nil
}

func (s *taskService) GetByID(id int) (*model.Task, error) {
	task, err := s.taskRepository.GetByID(id)
	if err != nil {
		if errors.Is(err, filebased.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return task, nil
}

func (s *taskService) GetList(userID int) ([]model.Task, error) {
	tasks, err := s.taskRepository.GetList(userID)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (s *taskService) GetStats(userID int) (model.TaskStats, error) {
	tasks, err := s.taskRepository.GetList(userID)
	if err != nil {
		return model.TaskStats{}, err
	}
	return domain.ComputeStats(tasks, time.Now()), nil
}

// GeneratePlanner replaces the user's schedule with a fresh greedy plan
// over their unfinished tasks (see ADR-0007). Finished and archived
// tasks are never scheduled.
func (s *taskService) GeneratePlanner(userID int, req model.PlannerRequest) (model.PlannerResponse, error) {
	start := time.Now()
	if req.StartDate != "" {
		parsed, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return model.PlannerResponse{}, fmt.Errorf("invalid start_date: %w", err)
		}
		start = parsed
	}
	days := req.Days
	if days <= 0 {
		days = 14
	}

	tasks, err := s.taskRepository.GetList(userID)
	if err != nil {
		return model.PlannerResponse{}, err
	}

	var candidates []model.Task
	for _, t := range tasks {
		if t.Status != domain.StatusCompleted && t.Status != domain.StatusArchived {
			candidates = append(candidates, t)
		}
	}

	blocks, unplanned := scheduler.Generate(scheduler.Input{
		Tasks:        candidates,
		Start:        start,
		Days:         days,
		DailyMinutes: req.DailyMinutes,
	})

	if blocks == nil {
		blocks = []model.StudyBlock{}
	}
	if unplanned == nil {
		unplanned = []int{}
	}

	if err := s.taskRepository.ReplaceStudyBlocks(userID, blocks); err != nil {
		return model.PlannerResponse{}, err
	}

	return model.PlannerResponse{Blocks: blocks, UnplannedTaskIDs: unplanned}, nil
}

func (s *taskService) ListStudyBlocks(userID int) ([]model.StudyBlock, error) {
	return s.taskRepository.GetStudyBlocks(userID)
}

func (s *taskService) GetTaskCategory(categoryID int, userID int) ([]model.TaskCategory, error) {
	task, err := s.taskRepository.GetTaskCategory(categoryID, userID)
	if err != nil {
		return nil, err
	}

	return task, nil
}
