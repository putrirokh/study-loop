package repository

import (
	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/model"
)

type CategoryRepository interface {
	Store(Category *model.Category) error
	Update(id int, category model.Category) error
	Delete(id int) error
	GetByID(id int) (*model.Category, error)
	GetList() ([]model.Category, error)
}

type categoryRepository struct {
	store db.Storage
}

func NewCategoryRepo(store db.Storage) *categoryRepository {
	return &categoryRepository{store}
}

func (c *categoryRepository) Store(Category *model.Category) error {
	return c.store.StoreCategory(*Category)
}

func (c *categoryRepository) Update(id int, category model.Category) error {
	err := c.store.UpdateCategory(id, category)
	if err != nil {
		return err
	}
	return nil
}

func (c *categoryRepository) Delete(id int) error {
	err := c.store.DeleteCategory(id)
	if err != nil {
		return err
	}
	return nil
}

func (c *categoryRepository) GetByID(id int) (*model.Category, error) {
	category, err := c.store.GetCategoryByID(id)

	return category, err
}

func (c *categoryRepository) GetList() ([]model.Category, error) {
	categories, err := c.store.GetCategories()
	if err != nil {
		return nil, err
	}
	return categories, nil
}
