package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"

	"github.com/putrirokh/studyloop/model"
	repo "github.com/putrirokh/studyloop/repository"
)

var (
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("wrong email or password")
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
		return *user, ErrEmailExists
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
		return "", ErrInvalidCredentials
	}

	// Generate a JWT signed with model.JwtKey, the same key the auth
	// middleware verifies with, carrying the user ID in the same claim
	// struct the middleware parses (see ADR-0001).
	tokenExp := time.Now().Add(time.Hour * 24).Unix() // 24 hours
	claims := &model.Claims{
		UserID: dbUser.ID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: tokenExp,
		},
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := jwtToken.SignedString(model.JwtKey)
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
