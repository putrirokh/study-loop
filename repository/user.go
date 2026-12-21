package repository

import (
	"github.com/putrirokh/study-loop/db/filebased"
	"github.com/putrirokh/study-loop/model"
)

type UserRepository interface {
	GetUserByEmail(email string) (model.User, error)
	CreateUser(user model.User) (model.User, error)
	GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error)
}

type userRepository struct {
	filebasedDb *filebased.Data
}

func NewUserRepo(filebasedDb *filebased.Data) *userRepository {
	return &userRepository{filebasedDb}
}

func (r *userRepository) GetUserByEmail(email string) (model.User, error) {
	user, err := r.filebasedDb.GetUserByEmail(email)
	if err != nil {
		return model.User{}, err
	}

	return user, nil
}

func (r *userRepository) CreateUser(user model.User) (model.User, error) {
	createdUser, err := r.filebasedDb.CreateUser(user)

	if err != nil {
		return model.User{}, err
	}

	return createdUser, nil
}

func (r *userRepository) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	userTaskCategories, err := r.filebasedDb.GetUserTaskCategory(userID)
	if err != nil {
		return nil, err
	}
	return userTaskCategories, nil
}
