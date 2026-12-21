package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/model"
	"github.com/putrirokh/study-loop/service"
)

type UserAPI interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	GetUserTaskCategory(c *gin.Context)
}

type userAPI struct {
	userService  service.UserService
	cookieDomain string
	cookieSecure bool
}

func NewUserAPI(userService service.UserService, cookieDomain string, cookieSecure bool) *userAPI {
	return &userAPI{userService, cookieDomain, cookieSecure}
}

func (u *userAPI) Register(c *gin.Context) {
	var user model.UserRegister

	if err := c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse("invalid decode json"))
		return
	}

	if user.Email == "" || user.Password == "" || user.Fullname == "" {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse("register data is empty"))
		return
	}

	var recordUser = model.User{
		Fullname: user.Fullname,
		Email:    user.Email,
		Password: user.Password,
	}

	recordUser, err := u.userService.Register(&recordUser)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			c.JSON(http.StatusConflict, model.NewErrorResponse(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.NewSuccessResponse("register success"))
}

func (u *userAPI) Login(c *gin.Context) {
	var userLogin model.UserLogin

	if err := c.BindJSON(&userLogin); err != nil {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse("invalid decode json"))
		return
	}

	if userLogin.Email == "" || userLogin.Password == "" {
		c.JSON(http.StatusBadRequest, model.NewErrorResponse("email or password is empty"))
		return
	}

	// Create a model.User instance from userLogin
	user := model.User{Email: userLogin.Email, Password: userLogin.Password}

	// Perform user login
	token, err := u.userService.Login(&user)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, model.NewErrorResponse(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, model.NewErrorResponse(err.Error()))
		return
	}

	// Set JWT token as an httpOnly cookie named "session_token"
	c.SetCookie("session_token", token, 3600, "/", u.cookieDomain, u.cookieSecure, true)

	// Respond with success message
	c.JSON(http.StatusOK, gin.H{"message": "login success"})
}

func (u *userAPI) GetUserTaskCategory(c *gin.Context) {
	// The auth middleware guarantees the "id" claim on this route; the
	// listing is scoped to the logged-in user (see ADR-0003).
	userID, _ := c.Get("id")

	// Call userService to get user task categories
	taskCategories, err := u.userService.GetUserTaskCategory(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewErrorResponse(err.Error()))
		return
	}

	// Respond with user task categories
	c.JSON(http.StatusOK, taskCategories)
}
