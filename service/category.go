package service

import (
	"github.com/putrirokh/study-loop/internal/events"
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
)

type CategoryService interface {
	Store(userID int, category *model.Category) error
	Update(userID int, id int, category model.Category) error
	Delete(userID int, id int) error
	GetByID(id int) (*model.Category, error)
	GetList() ([]model.Category, error)
}

type categoryService struct {
	categoryRepository repo.CategoryRepository
	activity           ActivityService
	hub                *events.Hub
}

func NewCategoryService(categoryRepository repo.CategoryRepository, activity ActivityService, hub *events.Hub) *categoryService {
	return &categoryService{categoryRepository, activity, hub}
}

// notify tells live-update subscribers that category data changed.
func (c *categoryService) notify() {
	if c.hub != nil {
		c.hub.Publish(events.Event{Type: "refresh"})
	}
}

// logActivity records an audit entry; a logging failure never fails the
// mutation it describes.
func (c *categoryService) logActivity(userID, entityID int, action string, detail interface{}) {
	if c.activity == nil {
		return
	}
	entry := model.ActivityLog{
		UserID:   userID,
		Entity:   "category",
		EntityID: entityID,
		Action:   action,
		Detail:   snapshot(detail),
	}
	_ = c.activity.Append(entry)
}

func (c *categoryService) Store(userID int, category *model.Category) error {
	err := c.categoryRepository.Store(category)
	if err != nil {
		return err
	}

	c.logActivity(userID, category.ID, "created", category)
	c.notify()
	return nil
}

func (c *categoryService) Update(userID int, id int, category model.Category) error {
	err := c.categoryRepository.Update(id, category)
	if err != nil {
		return err
	}

	c.logActivity(userID, id, "updated", category)
	c.notify()
	return nil
}

func (c *categoryService) Delete(userID int, id int) error {
	err := c.categoryRepository.Delete(id)
	if err != nil {
		return err
	}

	c.logActivity(userID, id, "deleted", nil)
	c.notify()
	return nil
}

func (c *categoryService) GetByID(id int) (*model.Category, error) {
	category, err := c.categoryRepository.GetByID(id)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (c *categoryService) GetList() ([]model.Category, error) {
	categories, err := c.categoryRepository.GetList()
	if err != nil {
		return nil, err
	}
	return categories, nil
}
