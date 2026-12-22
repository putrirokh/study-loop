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
	cookieSecure bool
}

func NewUserAPI(userService service.UserService, cookieSecure bool) *userAPI {
	return &userAPI{userService, cookieSecure}
}

// Register creates a new account.
//
// @Summary      Register
// @Description  Creates an account; the password is stored bcrypt-hashed.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body body model.UserRegister true "registration data"
// @Success      201 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      409 {object} model.ErrorResponse
// @Router       /user/register [post]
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

// Login authenticates a user and sets the session cookie.
//
// @Summary      Login
// @Description  Verifies credentials (bcrypt) and sets an httpOnly session_token cookie with a 24h JWT.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body body model.UserLogin true "credentials"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Router       /user/login [post]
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

	// Set the JWT as an httpOnly, SameSite=Lax session cookie. It is
	// host-only (no Domain attribute) so logout can clear it reliably
	// on any host (see ADR-0008).
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   u.cookieSecure,
	})

	// Respond with success message
	c.JSON(http.StatusOK, gin.H{"message": "login success"})
}

// GetUserTaskCategory lists the logged-in user's tasks with categories.
//
// @Summary      Own tasks with categories
// @Description  Returns the authenticated user's tasks joined with their category names.
// @Tags         users
// @Produce      json
// @Security     session_token
// @Success      200 {array} model.UserTaskCategory
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /user/tasks [get]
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
