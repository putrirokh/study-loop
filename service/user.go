package service

import (
	"github.com/putrirokh/studyloop/model"
	repo "github.com/putrirokh/studyloop/repository"
	"errors"
	"time"
	"github.com/golang-jwt/jwt"
)

type UserService interface {
	Register(user *model.User) (model.User, error)
	Login(user *model.User) (token string, err error)
	GetUserTaskCategory() ([]model.UserTaskCategory, error)
}

type userService struct {
	userRepo repo.UserRepository
}

func NewUserService(userRepository repo.UserRepository) UserService {
	return &userService{userRepository}
}

func (s *userService) Register(user *model.User) (model.User, error) {
	dbUser, err := s.userRepo.GetUserByEmail(user.Email)
	if err != nil {
		return *user, err
	}

	if dbUser.Email != "" || dbUser.ID != 0 {
		return *user, errors.New("email already exists")
	}

	user.CreatedAt = time.Now()

	newUser, err := s.userRepo.CreateUser(*user)
	if err != nil {
		return *user, err
	}

	return newUser, nil
}

func (s *userService) Login(user *model.User) (token string, err error) {
	dbUser, err := s.userRepo.GetUserByEmail(user.Email)
	if err != nil {
		return "", err
	}

	if dbUser.Email == "" || dbUser.Password != user.Password {
		return "", errors.New("wrong email or password")
	}

	// Generate JWT token
	tokenExp := time.Now().Add(time.Hour * 24).Unix() // Token expiration time (24 hours)
	claims := jwt.MapClaims{
		"userID": dbUser.ID,
		"exp":    tokenExp,
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := jwtToken.SignedString([]byte("your-secret-key")) // Replace "your-secret-key" with your actual secret key
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s *userService) GetUserTaskCategory() ([]model.UserTaskCategory, error) {
	userTaskCategories, err := s.userRepo.GetUserTaskCategory()
	if err != nil {
		return nil, err
	}
	return userTaskCategories, nil
}
