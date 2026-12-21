package repository

import (
	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/model"
)

type TaskRepository interface {
	Store(task *model.Task) error
	Update(task *model.Task) error
	Delete(id int) error
	GetByID(id int) (*model.Task, error)
	GetList(userID int) ([]model.Task, error)
	GetTaskCategory(categoryID int, userID int) ([]model.TaskCategory, error)
	ReplaceStudyBlocks(userID int, blocks []model.StudyBlock) error
	GetStudyBlocks(userID int) ([]model.StudyBlock, error)
}

type taskRepository struct {
	store db.Storage
}

func NewTaskRepo(store db.Storage) *taskRepository {
	return &taskRepository{store}
}

func (t *taskRepository) Store(task *model.Task) error {
	return t.store.StoreTask(*task)
}

func (t *taskRepository) Update(task *model.Task) error {
	err := t.store.UpdateTask(task.ID, *task)
	if err != nil {
		return err
	}
	return nil
}

func (t *taskRepository) Delete(id int) error {
	err := t.store.DeleteTask(id)
	if err != nil {
		return err
	}
	return nil
}

func (t *taskRepository) GetByID(id int) (*model.Task, error) {
	task, err := t.store.GetTaskByID(id)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (t *taskRepository) GetList(userID int) ([]model.Task, error) {
	tasks, err := t.store.GetTasks(userID)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (t *taskRepository) GetTaskCategory(categoryID int, userID int) ([]model.TaskCategory, error) {
	taskCategories, err := t.store.GetTaskListByCategory(categoryID, userID)
	if err != nil {
		return nil, err
	}
	return taskCategories, nil
}

func (t *taskRepository) ReplaceStudyBlocks(userID int, blocks []model.StudyBlock) error {
	return t.store.ReplaceStudyBlocks(userID, blocks)
}

func (t *taskRepository) GetStudyBlocks(userID int) ([]model.StudyBlock, error) {
	return t.store.GetStudyBlocks(userID)
}
