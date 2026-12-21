package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/model"
	"github.com/putrirokh/study-loop/service"
)

type ActivityAPI interface {
	List(c *gin.Context)
}

type activityAPI struct {
	activityService service.ActivityService
}

func NewActivityAPI(activityService service.ActivityService) *activityAPI {
	return &activityAPI{activityService}
}

// List returns the session user's audit trail, newest first.
//
// @Summary      Activity log
// @Description  Returns the authenticated user's recent activity entries (created/updated/deleted on tasks and categories), newest first.
// @Tags         activity
// @Produce      json
// @Security     session_token
// @Param        limit query int false "maximum entries (1-200, default 50)"
// @Success      200 {array} model.ActivityLog
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /activity/list [get]
func (a *activityAPI) List(c *gin.Context) {
	userID, ok := c.Get("id")
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	logs, err := a.activityService.List(userID.(int), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	if logs == nil {
		logs = []model.ActivityLog{}
	}

	c.JSON(http.StatusOK, logs)
}
