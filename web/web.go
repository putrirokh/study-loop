// Package web serves StudyLoop's server-rendered UI: plain
// html/template pages upgraded with htmx for partial updates. It reuses
// the same services as the JSON API — the UI is just another client
// (see ADR-0008).
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/internal/domain"
	"github.com/putrirokh/study-loop/middleware"
	"github.com/putrirokh/study-loop/model"
	"github.com/putrirokh/study-loop/service"
)

//go:embed templates
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// staticRoot strips the "static/" prefix so URLs map directly to files.
var staticRoot, _ = fs.Sub(staticFS, "static")

type Handler struct {
	users      service.UserService
	tasks      service.TaskService
	categories service.CategoryService
	activity   service.ActivityService
	tmpl       *template.Template
}

// New parses the embedded templates and returns the UI handler.
func New(
	users service.UserService,
	tasks service.TaskService,
	categories service.CategoryService,
	activity service.ActivityService,
) (*Handler, error) {
	tmpl, err := template.ParseFS(templateFS,
		"templates/*.html",
		"templates/fragments/*.html",
	)
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}
	return &Handler{
		users:      users,
		tasks:      tasks,
		categories: categories,
		activity:   activity,
		tmpl:       tmpl,
	}, nil
}

// Register mounts the UI routes. Public pages (login/register) are on
// the engine directly; everything else sits behind the session
// middleware, which redirects browsers to /login when the cookie is
// missing.
func (h *Handler) Register(r *gin.Engine) {
	r.StaticFS("/static", http.FS(staticRoot))

	r.GET("/login", h.loginPage)
	r.POST("/login", h.loginSubmit)
	r.POST("/register", h.registerSubmit)
	r.POST("/logout", h.logout)

	app := r.Group("/")
	app.Use(middleware.Auth())
	app.GET("/", h.dashboard)
	app.GET("/categories", h.categoriesPage)
	app.GET("/activity", h.activityPage)
	app.GET("/app/tasks", h.tasksFragment)
	app.POST("/app/tasks", h.addTask)
	app.GET("/app/tasks/:id/edit", h.taskEditForm)
	app.POST("/app/tasks/:id/:action", h.taskAction)
	app.GET("/app/planner", h.plannerFragment)
	app.POST("/app/planner", h.generatePlanner)
	app.GET("/app/stats", h.statsFragment)
	app.GET("/app/activity", h.activityFragment)
	app.GET("/app/categories", h.categoriesFragment)
	app.POST("/app/categories", h.categoryAdd)
	app.POST("/app/categories/:id/rename", h.categoryRename)
	app.POST("/app/categories/:id/delete", h.categoryDelete)
}

func (h *Handler) render(c *gin.Context, name string, data any) {
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(c.Writer, name, data); err != nil {
		c.Status(http.StatusInternalServerError)
	}
}

// ---- auth pages ----

func (h *Handler) loginPage(c *gin.Context) {
	h.render(c, "login.html", gin.H{})
}

func (h *Handler) loginSubmit(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")

	token, err := h.users.Login(&model.User{Email: email, Password: password})
	if err != nil {
		h.render(c, "login.html", gin.H{"Error": "Wrong email or password."})
		return
	}

	setSessionCookie(c.Writer, token, 3600)
	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) registerSubmit(c *gin.Context) {
	fullname := strings.TrimSpace(c.PostForm("fullname"))
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")

	_, err := h.users.Register(&model.User{Fullname: fullname, Email: email, Password: password})
	if err != nil {
		h.render(c, "login.html", gin.H{"Error": friendlyRegisterError(err)})
		return
	}

	h.render(c, "login.html", gin.H{"Success": "Account created — sign in below."})
}

func (h *Handler) logout(c *gin.Context) {
	setSessionCookie(c.Writer, "", -1)
	c.Redirect(http.StatusSeeOther, "/login")
}

func setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func friendlyRegisterError(err error) string {
	switch {
	case strings.Contains(err.Error(), "email already exists"):
		return "That email is already registered — sign in instead."
	case strings.Contains(err.Error(), "is empty"):
		return "All fields are required."
	default:
		return "Could not create the account, please try again."
	}
}

// ---- dashboard ----

func (h *Handler) dashboard(c *gin.Context) {
	userID := c.MustGet("id").(int)

	dashboard := gin.H{
		"Stats":      h.statsData(userID),
		"Categories": h.categoriesForForm(),
		"TaskList":   h.buildTaskListData(userID, ""),
		"Planner":    h.buildPlannerData(userID),
		"Activity":   h.buildActivityData(userID, 10),
	}
	h.render(c, "dashboard.html", dashboard)
}

// statsData builds the numbers behind the stat cards (shared by the
// dashboard page and the /app/stats fragment the live updates refresh).
func (h *Handler) statsData(userID int) gin.H {
	stats, err := h.tasks.GetStats(userID)
	if err != nil {
		return gin.H{"Total": 0, "Open": 0, "Overdue": 0, "Rate30": 0.0}
	}
	return gin.H{
		"Total":   stats.TotalTasks,
		"Open":    stats.ByStatus[domain.StatusTodo] + stats.ByStatus[domain.StatusInProgress],
		"Overdue": stats.Overdue,
		"Rate30":  stats.CompletionRate30d,
	}
}

func (h *Handler) categoriesForForm() []model.Category {
	categories, err := h.categories.GetList()
	if err != nil {
		return []model.Category{}
	}
	return categories
}

// ---- task fragments ----

type TaskView struct {
	ID           int
	Title        string
	CategoryName string
	Deadline     string
	Priority     int
	Status       string
	StatusClass  string
	Overdue      bool
	CanStart     bool
	CanComplete  bool
	CanArchive   bool
	CanRestart   bool
}

type TaskListData struct {
	Tasks []TaskView
	Error string
}

// EditTaskData powers the inline edit row.
type EditTaskData struct {
	Task       model.Task
	Categories []model.Category
	Error      string
}

func statusClass(status string) string {
	return strings.ReplaceAll(strings.ToLower(status), " ", "-")
}

func buildTaskViews(tasks []model.Task, categories []model.Category) []TaskView {
	categoryNames := map[int]string{}
	for _, cat := range categories {
		categoryNames[cat.ID] = cat.Name
	}

	today := time.Now().Format("2006-01-02")
	views := make([]TaskView, 0, len(tasks))
	for _, t := range tasks {
		views = append(views, TaskView{
			ID:           t.ID,
			Title:        t.Title,
			CategoryName: categoryNames[t.CategoryID],
			Deadline:     t.Deadline,
			Priority:     t.Priority,
			Status:       t.Status,
			StatusClass:  statusClass(t.Status),
			Overdue:      t.Deadline < today && t.Status != domain.StatusCompleted && t.Status != domain.StatusArchived,
			CanStart:     t.Status != domain.StatusInProgress && domain.CanTransition(t.Status, domain.StatusInProgress),
			CanComplete:  t.Status != domain.StatusCompleted && domain.CanTransition(t.Status, domain.StatusCompleted),
			CanArchive:   t.Status != domain.StatusArchived && domain.CanTransition(t.Status, domain.StatusArchived),
			CanRestart:   t.Status != domain.StatusTodo && domain.CanTransition(t.Status, domain.StatusTodo),
		})
	}
	return views
}

func (h *Handler) buildTaskListData(userID int, errMessage string) TaskListData {
	tasks, err := h.tasks.GetList(userID)
	if err != nil {
		tasks = []model.Task{}
	}
	return TaskListData{Tasks: buildTaskViews(tasks, h.categoriesForForm()), Error: errMessage}
}

func (h *Handler) renderTasks(c *gin.Context, userID int, errMessage string) {
	h.render(c, "tasks", h.buildTaskListData(userID, errMessage))
}

func (h *Handler) tasksFragment(c *gin.Context) {
	userID := c.MustGet("id").(int)

	data := h.buildTaskListData(userID, "")
	if filter := c.Query("status"); filter != "" && filter != "all" {
		status, err := domain.NormalizeStatus(filter)
		if err != nil {
			data.Error = err.Error()
		} else {
			filtered := make([]TaskView, 0, len(data.Tasks))
			for _, v := range data.Tasks {
				if v.Status == status {
					filtered = append(filtered, v)
				}
			}
			data.Tasks = filtered
		}
	}

	h.render(c, "tasks", data)
}

func (h *Handler) addTask(c *gin.Context) {
	userID := c.MustGet("id").(int)

	title := strings.TrimSpace(c.PostForm("title"))
	deadline := c.PostForm("deadline")
	if title == "" || deadline == "" {
		h.renderTasks(c, userID, "Title and deadline are required.")
		return
	}
	if _, err := time.Parse("2006-01-02", deadline); err != nil {
		h.renderTasks(c, userID, "Deadline must be a date (YYYY-MM-DD).")
		return
	}

	priority, _ := strconv.Atoi(c.PostForm("priority"))
	if priority < 1 || priority > 5 {
		priority = 3
	}
	estimate, _ := strconv.Atoi(c.PostForm("estimate_minutes"))
	if estimate < 0 {
		estimate = 0
	}
	categoryID, _ := strconv.Atoi(c.PostForm("category_id"))

	task := model.Task{
		Title:           title,
		Deadline:        deadline,
		Priority:        priority,
		Status:          domain.StatusTodo, // form-created tasks start in Todo
		CategoryID:      categoryID,
		UserID:          userID, // owner from the session, never the form
		EstimateMinutes: estimate,
	}
	if err := h.tasks.Store(&task); err != nil {
		h.renderTasks(c, userID, "Could not save the task.")
		return
	}

	h.renderTasks(c, userID, "")
}

// taskAction handles the per-row buttons: start / restart / complete /
// archive / delete / update, then re-renders the list. "update" is the
// Save button of the inline edit form — it changes fields, never the
// lifecycle status.
func (h *Handler) taskAction(c *gin.Context) {
	userID := c.MustGet("id").(int)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	existing, err := h.tasks.GetByID(id)
	if err != nil || existing.UserID != userID {
		// Hide other users' tasks behind a uniform 404.
		c.Status(http.StatusNotFound)
		return
	}

	var newStatus string
	switch c.Param("action") {
	case "start":
		newStatus = domain.StatusInProgress
	case "restart":
		newStatus = domain.StatusTodo
	case "complete":
		newStatus = domain.StatusCompleted
	case "archive":
		newStatus = domain.StatusArchived
	case "update":
		h.updateTaskFields(c, userID, existing)
		return
	case "delete":
		if err := h.tasks.Delete(userID, id); err != nil {
			h.renderTasks(c, userID, "Could not delete the task.")
			return
		}
		h.renderTasks(c, userID, "")
		return
	default:
		c.Status(http.StatusBadRequest)
		return
	}

	updated, err := domain.ApplyUpdate(*existing, newStatus, time.Now())
	if err != nil {
		h.renderTasks(c, userID, err.Error())
		return
	}

	if err := h.tasks.Update(userID, &updated); err != nil {
		h.renderTasks(c, userID, "Could not update the task.")
		return
	}

	h.renderTasks(c, userID, "")
}

// updateTaskFields applies the edit form: fields change, the lifecycle
// status and ownership stay as they are.
func (h *Handler) updateTaskFields(c *gin.Context, userID int, existing *model.Task) {
	title := strings.TrimSpace(c.PostForm("title"))
	deadline := c.PostForm("deadline")
	if title == "" || deadline == "" {
		h.renderEditForm(c, *existing, h.categoriesForForm(), "Title and deadline are required.")
		return
	}
	if _, err := time.Parse("2006-01-02", deadline); err != nil {
		h.renderEditForm(c, *existing, h.categoriesForForm(), "Deadline must be a date (YYYY-MM-DD).")
		return
	}

	priority, _ := strconv.Atoi(c.PostForm("priority"))
	if priority < 1 || priority > 5 {
		priority = existing.Priority
	}
	estimate, _ := strconv.Atoi(c.PostForm("estimate_minutes"))
	if estimate < 0 {
		estimate = existing.EstimateMinutes
	}
	categoryID, _ := strconv.Atoi(c.PostForm("category_id"))

	updated := *existing
	updated.Title = title
	updated.Deadline = deadline
	updated.Priority = priority
	updated.CategoryID = categoryID
	updated.EstimateMinutes = estimate
	updated.Version = existing.Version + 1

	if err := h.tasks.Update(userID, &updated); err != nil {
		h.renderEditForm(c, *existing, h.categoriesForForm(), "Could not save the task.")
		return
	}

	h.renderTasks(c, userID, "")
}

func (h *Handler) renderEditForm(c *gin.Context, task model.Task, categories []model.Category, errMessage string) {
	h.render(c, "edit-task", EditTaskData{Task: task, Categories: categories, Error: errMessage})
}

// taskEditForm renders the inline edit row for one task.
func (h *Handler) taskEditForm(c *gin.Context) {
	userID := c.MustGet("id").(int)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	existing, err := h.tasks.GetByID(id)
	if err != nil || existing.UserID != userID {
		c.Status(http.StatusNotFound)
		return
	}

	h.render(c, "edit-task", EditTaskData{Task: *existing, Categories: h.categoriesForForm()})
}

// ---- planner fragment ----

type BlockItem struct {
	Title   string
	Minutes int
}

type DayView struct {
	Date         string
	TotalMinutes int
	Items        []BlockItem
}

type PlannerData struct {
	Generated bool
	ByDay     []DayView
	Unplanned []string
	Error     string
}

func (h *Handler) buildPlannerData(userID int) PlannerData {
	blocks, err := h.tasks.ListStudyBlocks(userID)
	if err != nil {
		blocks = nil
	}
	if len(blocks) == 0 {
		return PlannerData{}
	}
	return PlannerData{Generated: true, ByDay: groupBlocksByDay(h.tasks, userID, blocks)}
}

func groupBlocksByDay(tasks service.TaskService, userID int, blocks []model.StudyBlock) []DayView {
	titles := map[int]string{}
	if list, err := tasks.GetList(userID); err == nil {
		for _, t := range list {
			titles[t.ID] = t.Title
		}
	}

	byDate := map[string]*DayView{}
	var order []string
	for _, b := range blocks {
		day, ok := byDate[b.Date]
		if !ok {
			day = &DayView{Date: b.Date}
			byDate[b.Date] = day
			order = append(order, b.Date)
		}
		day.TotalMinutes += b.Minutes
		title := titles[b.TaskID]
		if title == "" {
			title = fmt.Sprintf("task #%d", b.TaskID)
		}
		day.Items = append(day.Items, BlockItem{Title: title, Minutes: b.Minutes})
	}

	days := make([]DayView, 0, len(order))
	for _, date := range order {
		days = append(days, *byDate[date])
	}
	return days
}

func (h *Handler) generatePlanner(c *gin.Context) {
	userID := c.MustGet("id").(int)

	dailyMinutes, _ := strconv.Atoi(c.PostForm("daily_minutes"))
	days, _ := strconv.Atoi(c.PostForm("days"))
	req := model.PlannerRequest{DailyMinutes: dailyMinutes, Days: days, StartDate: c.PostForm("start_date")}

	if req.DailyMinutes <= 0 {
		h.render(c, "planner", PlannerData{Error: "Daily minutes must be positive."})
		return
	}
	if req.StartDate != "" {
		parsed, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			h.render(c, "planner", PlannerData{Error: "Start date must be a valid date (YYYY-MM-DD)."})
			return
		}
		if parsed.Format("2006-01-02") < time.Now().Format("2006-01-02") {
			h.render(c, "planner", PlannerData{Error: "Start date must be today or later."})
			return
		}
	}

	resp, err := h.tasks.GeneratePlanner(userID, req)
	if err != nil {
		h.render(c, "planner", PlannerData{Error: "Could not generate the plan."})
		return
	}

	data := h.buildPlannerData(userID)
	data.Generated = true

	// Show unplanned tasks by title, not bare IDs.
	if len(resp.UnplannedTaskIDs) > 0 {
		if list, err := h.tasks.GetList(userID); err == nil {
			byID := map[int]model.Task{}
			for _, t := range list {
				byID[t.ID] = t
			}
			for _, id := range resp.UnplannedTaskIDs {
				if t, ok := byID[id]; ok {
					data.Unplanned = append(data.Unplanned, t.Title)
				}
			}
		}
	}

	h.render(c, "planner", data)
}

// Fragment endpoints for live updates: the dashboard subscribes to the
// SSE stream and re-fetches these when data changes (see ADR-0009).
func (h *Handler) statsFragment(c *gin.Context) {
	userID := c.MustGet("id").(int)
	h.render(c, "stats", h.statsData(userID))
}

func (h *Handler) plannerFragment(c *gin.Context) {
	userID := c.MustGet("id").(int)
	h.render(c, "planner", h.buildPlannerData(userID))
}

func (h *Handler) activityFragment(c *gin.Context) {
	userID := c.MustGet("id").(int)
	h.render(c, "activity", h.buildActivityData(userID, 10))
}

// ---- categories page ----

type CategoryListData struct {
	Categories []model.Category
	Error      string
}

func (h *Handler) buildCategoryListData(errMessage string) CategoryListData {
	cats, err := h.categories.GetList()
	if err != nil {
		cats = []model.Category{}
	}
	return CategoryListData{Categories: cats, Error: errMessage}
}

func (h *Handler) categoriesPage(c *gin.Context) {
	h.render(c, "categories.html", gin.H{"List": h.buildCategoryListData("")})
}

func (h *Handler) categoriesFragment(c *gin.Context) {
	h.render(c, "categories", h.buildCategoryListData(""))
}

func (h *Handler) categoryAdd(c *gin.Context) {
	userID := c.MustGet("id").(int)

	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" {
		h.render(c, "categories", h.buildCategoryListData("Category name is required."))
		return
	}
	if existing, err := h.categories.GetList(); err == nil {
		for _, cat := range existing {
			if strings.EqualFold(cat.Name, name) {
				h.render(c, "categories", h.buildCategoryListData("A category with this name already exists."))
				return
			}
		}
	}

	if err := h.categories.Store(userID, &model.Category{Name: name}); err != nil {
		h.render(c, "categories", h.buildCategoryListData("Could not save the category."))
		return
	}

	h.render(c, "categories", h.buildCategoryListData(""))
}

func (h *Handler) categoryRename(c *gin.Context) {
	userID := c.MustGet("id").(int)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" {
		h.render(c, "categories", h.buildCategoryListData("Category name is required."))
		return
	}

	if err := h.categories.Update(userID, id, model.Category{ID: id, Name: name}); err != nil {
		h.render(c, "categories", h.buildCategoryListData("Could not rename the category."))
		return
	}

	h.render(c, "categories", h.buildCategoryListData(""))
}

func (h *Handler) categoryDelete(c *gin.Context) {
	userID := c.MustGet("id").(int)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	if err := h.categories.Delete(userID, id); err != nil {
		h.render(c, "categories", h.buildCategoryListData("Could not delete the category."))
		return
	}

	h.render(c, "categories", h.buildCategoryListData(""))
}

// ---- activity page ----

func (h *Handler) activityPage(c *gin.Context) {
	userID := c.MustGet("id").(int)

	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	h.render(c, "activity_page.html", gin.H{
		"Activity": h.buildActivityData(userID, limit),
		"Limit":    limit,
	})
}

// ---- activity fragment ----

type ActivityView struct {
	Action string // created | updated | deleted (drives the badge)
	Phrase string // human sentence: "Added a task", "Deleted a category"
	When   string
}

// activityPhrase turns the raw action + entity into a short sentence a
// person can read without knowing the data model.
func activityPhrase(e model.ActivityLog) string {
	verb := "Changed"
	switch e.Action {
	case "created":
		verb = "Added"
	case "updated":
		verb = "Updated"
	case "deleted":
		verb = "Deleted"
	}
	return fmt.Sprintf("%s a %s", verb, e.Entity)
}

func buildActivityData(entries []model.ActivityLog) []ActivityView {
	views := make([]ActivityView, 0, len(entries))
	for _, e := range entries {
		views = append(views, ActivityView{
			Action: e.Action,
			Phrase: activityPhrase(e),
			When:   e.CreatedAt.Format("Jan 2, 15:04"),
		})
	}
	return views
}

func (h *Handler) buildActivityData(userID int, limit int) []ActivityView {
	entries, err := h.activity.List(userID, limit)
	if err != nil {
		return []ActivityView{}
	}
	return buildActivityData(entries)
}
