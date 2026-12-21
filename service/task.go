package service

import (
	"errors"

	"github.com/putrirokh/study-loop/db/filebased"
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
)

// ErrTaskNotFound is returned when a task ID does not exist. Handlers map
// it to 404 instead of leaking storage details.
var ErrTaskNotFound = errors.New("task not found")

type TaskService interface {
	Store(task *model.Task) error
	Update(task *model.Task) error
	Delete(id int) error
	GetByID(id int) (*model.Task, error)
	GetList() ([]model.Task, error)
	GetTaskCategory(id int) ([]model.TaskCategory, error)
}

type taskService struct {
	taskRepository repo.TaskRepository
}

func NewTaskService(taskRepository repo.TaskRepository) TaskService {
	return &taskService{taskRepository}
}

func (c *taskService) Store(task *model.Task) error {
	err := c.taskRepository.Store(task)
	if err != nil {
		return err
	}

	return nil
}

func (s *taskService) Update(task *model.Task) error {
	err := s.taskRepository.Update(task)
	if err != nil {
		return err
	}

	return nil
}

func (s *taskService) Delete(id int) error {
	err := s.taskRepository.Delete(id)
	if err != nil {
		return err
	}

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

func (s *taskService) GetList() ([]model.Task, error) {
	tasks, err := s.taskRepository.GetList()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (s *taskService) GetTaskCategory(id int) ([]model.TaskCategory, error) {
	task, err := s.taskRepository.GetTaskCategory(id)
	if err != nil {
		return nil, err
	}

	return task, nil
}
