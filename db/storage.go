// Package db defines the storage contract shared by every storage driver.
package db

import (
	"errors"

	"github.com/putrirokh/study-loop/model"
)

// ErrRecordNotFound is returned by every driver when a record does not
// exist. Callers should test for it with errors.Is.
var ErrRecordNotFound = errors.New("record not found")

// Storage is the full persistence contract of the application. Drivers
// (bbolt file store, PostgreSQL) implement it; repositories depend only
// on this interface, so the backend is swappable by configuration
// (see ADR-0004).
type Storage interface {
	// Users
	GetUserByEmail(email string) (model.User, error)
	GetUserByID(id int) (model.User, error)
	GetUsers() ([]model.User, error)
	CreateUser(user model.User) (model.User, error)
	GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error)

	// Tasks
	StoreTask(task model.Task) error
	UpdateTask(id int, task model.Task) error
	DeleteTask(id int) error
	GetTaskByID(id int) (*model.Task, error)
	GetTasks(userID int) ([]model.Task, error)
	GetTaskListByCategory(categoryID int, userID int) ([]model.TaskCategory, error)

	// Categories
	StoreCategory(category model.Category) error
	UpdateCategory(id int, category model.Category) error
	DeleteCategory(id int) error
	GetCategoryByID(id int) (*model.Category, error)
	GetCategories() ([]model.Category, error)

	// Study planner blocks (replaces the user's previous schedule)
	ReplaceStudyBlocks(userID int, blocks []model.StudyBlock) error
	GetStudyBlocks(userID int) ([]model.StudyBlock, error)

	// Activity log
	AppendActivity(entry model.ActivityLog) error
	GetActivity(userID int, limit int) ([]model.ActivityLog, error)

	// Lifecycle
	CloseDB() error
}
