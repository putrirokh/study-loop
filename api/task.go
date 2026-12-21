package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/internal/domain"
	"github.com/putrirokh/study-loop/model"
	"github.com/putrirokh/study-loop/service"
)

type TaskAPI interface {
	AddTask(c *gin.Context)
	UpdateTask(c *gin.Context)
	DeleteTask(c *gin.Context)
	GetTaskByID(c *gin.Context)
	GetTaskList(c *gin.Context)
	GetTaskListByCategory(c *gin.Context)
	GetTaskStats(c *gin.Context)
	GeneratePlanner(c *gin.Context)
	GetStudyBlocks(c *gin.Context)
}

type taskAPI struct {
	taskService service.TaskService
}

func NewTaskAPI(taskRepo service.TaskService) *taskAPI {
	return &taskAPI{taskRepo}
}

// currentUserID returns the authenticated user's ID set by the auth
// middleware. Handlers behind the middleware can rely on it existing.
func (t *taskAPI) currentUserID(c *gin.Context) (int, bool) {
	id, exists := c.Get("id")
	if !exists {
		return 0, false
	}
	userID, ok := id.(int)
	return userID, ok
}

// authorizeTaskOwner loads the task and verifies it belongs to the
// session user. Resources owned by other users are reported as not
// found so their existence is not leaked (see ADR-0003).
func (t *taskAPI) authorizeTaskOwner(c *gin.Context, taskID int) (*model.Task, bool) {
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return nil, false
	}

	existing, err := t.taskService.GetByID(taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "task not found"})
		} else {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		}
		return nil, false
	}

	if existing.UserID != userID {
		c.JSON(http.StatusNotFound, model.ErrorResponse{Error: "task not found"})
		return nil, false
	}

	return existing, true
}

// AddTask creates a task owned by the session user.
//
// @Summary      Add task
// @Description  Creates a task; the owner always comes from the session, client user_id is ignored.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     session_token
// @Param        body body model.Task true "task data"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/add [post]
func (t *taskAPI) AddTask(c *gin.Context) {
	var newTask model.Task
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	status, err := domain.NormalizeStatus(newTask.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}
	newTask.Status = status

	// The owner always comes from the session; client-supplied user_id
	// values are ignored (see ADR-0003).
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}
	newTask.UserID = userID

	err = t.taskService.Store(&newTask)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "add task success"})
}

// UpdateTask updates the session user's task.
//
// @Summary      Update task
// @Description  Updates a task owned by the authenticated user; other users' tasks answer 404.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     session_token
// @Param        id   path int        true "task ID"
// @Param        body body model.Task true "new task data"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      404 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/update/{id} [put]
func (t *taskAPI) UpdateTask(c *gin.Context) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid task ID"})
		return
	}

	existing, ok := t.authorizeTaskOwner(c, taskID)
	if !ok {
		return
	}

	var updatedTask model.Task
	if err := c.ShouldBindJSON(&updatedTask); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	status, err := domain.NormalizeStatus(updatedTask.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	// Lifecycle rule: the move must be allowed by the state machine
	// (see ADR-0006).
	if !domain.CanTransition(existing.Status, status) {
		c.JSON(http.StatusConflict, model.ErrorResponse{Error: domain.TransitionError(existing.Status, status).Error()})
		return
	}

	// Optimistic locking: clients that send a version must match the
	// current one; omitted (0) skips the check (see ADR-0006).
	if updatedTask.Version != 0 && updatedTask.Version != existing.Version {
		c.JSON(http.StatusConflict, model.ErrorResponse{Error: "task was modified by someone else, reload and retry"})
		return
	}

	updatedTask.ID = taskID
	updatedTask.UserID = existing.UserID // ownership never changes via update
	updatedTask.Status = status
	updatedTask.Version = existing.Version + 1
	switch {
	case status == domain.StatusCompleted && existing.Status != domain.StatusCompleted:
		now := time.Now()
		updatedTask.CompletedAt = &now
	case existing.Status == domain.StatusCompleted && status != domain.StatusCompleted:
		updatedTask.CompletedAt = nil
	default:
		updatedTask.CompletedAt = existing.CompletedAt
	}

	if err := t.taskService.Update(existing.UserID, &updatedTask); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "update task success"})
}

// DeleteTask deletes the session user's task.
//
// @Summary      Delete task
// @Description  Deletes a task owned by the authenticated user; other users' tasks answer 404.
// @Tags         tasks
// @Produce      json
// @Security     session_token
// @Param        id path int true "task ID"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      404 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/delete/{id} [delete]
func (t *taskAPI) DeleteTask(c *gin.Context) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid task ID"})
		return
	}

	existing, ok := t.authorizeTaskOwner(c, taskID)
	if !ok {
		return
	}

	if err := t.taskService.Delete(existing.UserID, taskID); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "delete task success"})
}

// GetTaskByID returns one of the session user's tasks.
//
// @Summary      Get task by ID
// @Description  Returns the task when owned by the authenticated user; otherwise 404.
// @Tags         tasks
// @Produce      json
// @Security     session_token
// @Param        id path int true "task ID"
// @Success      200 {object} model.Task
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      404 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/get/{id} [get]
func (t *taskAPI) GetTaskByID(c *gin.Context) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid task ID"})
		return
	}

	existing, ok := t.authorizeTaskOwner(c, taskID)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, existing)
}

// GetTaskList lists the session user's tasks.
//
// @Summary      List own tasks
// @Description  Returns the authenticated user's tasks, ordered by ID.
// @Tags         tasks
// @Produce      json
// @Security     session_token
// @Success      200 {array} model.Task
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/list [get]
// GetTaskStats returns productivity analytics for the session user.
//
// @Summary      Task statistics
// @Description  Totals, by-status counts, overdue count, 7/30-day completion rates and priority distribution for the authenticated user.
// @Tags         tasks
// @Produce      json
// @Security     session_token
// @Success      200 {object} model.TaskStats
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/stats [get]
func (t *taskAPI) GetTaskStats(c *gin.Context) {
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	stats, err := t.taskService.GetStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GeneratePlanner distributes the session user's study time.
//
// @Summary      Generate study plan
// @Description  Greedily schedules unfinished tasks into daily study blocks: earliest deadline first, higher priority as tiebreaker, never past a deadline, never overbooking a day. Replaces the previous plan and reports tasks that could not fit.
// @Tags         planner
// @Accept       json
// @Produce      json
// @Security     session_token
// @Param        body body model.PlannerRequest true "capacity and horizon"
// @Success      200 {object} model.PlannerResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/planner/generate [post]
func (t *taskAPI) GeneratePlanner(c *gin.Context) {
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	var req model.PlannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}
	if req.DailyMinutes <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "daily_minutes must be positive"})
		return
	}
	if req.Days > 365 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "days must be 365 or less"})
		return
	}

	resp, err := t.taskService.GeneratePlanner(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetStudyBlocks returns the current generated schedule.
//
// @Summary      List study blocks
// @Description  Returns the user's most recently generated study blocks, in day order.
// @Tags         planner
// @Produce      json
// @Security     session_token
// @Success      200 {array} model.StudyBlock
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/planner/blocks [get]
func (t *taskAPI) GetStudyBlocks(c *gin.Context) {
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	blocks, err := t.taskService.ListStudyBlocks(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}
	if blocks == nil {
		blocks = []model.StudyBlock{}
	}

	c.JSON(http.StatusOK, blocks)
}

func (t *taskAPI) GetTaskList(c *gin.Context) {
	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	tasks, err := t.taskService.GetList(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTaskListByCategory lists the session user's tasks in one category.
//
// @Summary      Tasks by category
// @Description  Returns the authenticated user's tasks of a category, with the category name.
// @Tags         tasks
// @Produce      json
// @Security     session_token
// @Param        id path int true "category ID"
// @Success      200 {array} model.TaskCategory
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /task/category/{id} [get]
func (t *taskAPI) GetTaskListByCategory(c *gin.Context) {
	categoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid category ID"})
		return
	}

	userID, ok := t.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{Error: "unauthorized"})
		return
	}

	taskCategories, err := t.taskService.GetTaskCategory(categoryID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, taskCategories)
}
