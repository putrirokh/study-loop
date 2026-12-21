package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"

	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
)

var (
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("wrong email or password")
)

type UserService interface {
	Register(user *model.User) (model.User, error)
	Login(user *model.User) (token string, err error)
	GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error)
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

	// Only the bcrypt hash is persisted; the plaintext never reaches the
	// database (see ADR-0002).
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return *user, err
	}
	user.Password = string(hashed)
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

	// A missing user and a bad password are indistinguishable by design.
	if dbUser.Email == "" ||
		bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password)) != nil {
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

func (s *userService) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	userTaskCategories, err := s.userRepo.GetUserTaskCategory(userID)
	if err != nil {
		return nil, err
	}
	return userTaskCategories, nil
}
