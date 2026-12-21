package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"

	"github.com/putrirokh/study-loop/model"
)

// fakeUserRepo is an in-memory UserRepository for unit-testing the user
// service without touching the real database.
type fakeUserRepo struct {
	users map[string]model.User
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[string]model.User{}}
}

func (f *fakeUserRepo) GetUserByEmail(email string) (model.User, error) {
	return f.users[email], nil
}

func (f *fakeUserRepo) CreateUser(user model.User) (model.User, error) {
	user.ID = len(f.users) + 1
	user.CreatedAt = time.Now()
	f.users[user.Email] = user
	return user, nil
}

func (f *fakeUserRepo) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	return nil, nil
}

func newTestUserService() (UserService, *fakeUserRepo) {
	repo := newFakeUserRepo()
	return NewUserService(repo), repo
}

func TestRegisterHashesPassword(t *testing.T) {
	svc, repo := newTestUserService()

	registered, err := svc.Register(&model.User{
		Fullname: "Ada",
		Email:    "ada@mail.com",
		Password: "s3cret!",
	})
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	stored := repo.users["ada@mail.com"]
	if stored.Password == "s3cret!" {
		t.Fatal("plaintext password was persisted")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte("s3cret!")) != nil {
		t.Fatalf("stored value %q is not a bcrypt hash of the password", stored.Password)
	}
	if registered.ID != 1 {
		t.Fatalf("expected ID 1, got %d", registered.ID)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc, _ := newTestUserService()
	user := &model.User{Fullname: "Ada", Email: "ada@mail.com", Password: "s3cret!"}

	if _, err := svc.Register(user); err != nil {
		t.Fatalf("first Register returned error: %v", err)
	}
	if _, err := svc.Register(user); err != ErrEmailExists {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}
}

func TestLoginUnknownEmail(t *testing.T) {
	svc, _ := newTestUserService()

	_, err := svc.Login(&model.User{Email: "nobody@mail.com", Password: "pw"})
	if err != ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc, _ := newTestUserService()

	if _, err := svc.Register(&model.User{Fullname: "Ada", Email: "ada@mail.com", Password: "s3cret!"}); err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	_, err := svc.Login(&model.User{Email: "ada@mail.com", Password: "wrong"})
	if err != ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLoginSuccessToken(t *testing.T) {
	svc, _ := newTestUserService()

	if _, err := svc.Register(&model.User{Fullname: "Ada", Email: "ada@mail.com", Password: "s3cret!"}); err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	tokenString, err := svc.Login(&model.User{Email: "ada@mail.com", Password: "s3cret!"})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}

	claims := &model.Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return model.JwtKey, nil
	})
	if err != nil {
		t.Fatalf("token did not verify with model.JwtKey: %v", err)
	}
	if !token.Valid {
		t.Fatal("token invalid")
	}
	if claims.UserID != 1 {
		t.Fatalf("expected UserID 1 in claims, got %d", claims.UserID)
	}
	if claims.ExpiresAt <= time.Now().Unix() {
		t.Fatal("token has no future expiry")
	}
}

func TestGetUserTaskCategoryScoped(t *testing.T) {
	svc, _ := newTestUserService()

	rows, err := svc.GetUserTaskCategory(1)
	if err != nil {
		t.Fatalf("GetUserTaskCategory returned error: %v", err)
	}
	if rows != nil {
		t.Fatalf("expected no rows for empty repo, got %v", rows)
	}
}
