package repository

import (
	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/model"
)

type UserRepository interface {
	GetUserByEmail(email string) (model.User, error)
	CreateUser(user model.User) (model.User, error)
	GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error)
}

type userRepository struct {
	store db.Storage
}

func NewUserRepo(store db.Storage) *userRepository {
	return &userRepository{store}
}

func (r *userRepository) GetUserByEmail(email string) (model.User, error) {
	user, err := r.store.GetUserByEmail(email)
	if err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (r *userRepository) CreateUser(user model.User) (model.User, error) {
	createdUser, err := r.store.CreateUser(user)
	if err != nil {
		return model.User{}, err
	}

	return createdUser, nil
}

func (r *userRepository) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	userTaskCategories, err := r.store.GetUserTaskCategory(userID)
	if err != nil {
		return nil, err
	}
	return userTaskCategories, nil
}
