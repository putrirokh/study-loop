package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/api"
	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/db/filebased"
	"github.com/putrirokh/study-loop/internal/config"
	"github.com/putrirokh/study-loop/middleware"
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
	"github.com/putrirokh/study-loop/service"
)

type APIHandler struct {
	UserAPIHandler     api.UserAPI
	CategoryAPIHandler api.CategoryAPI
	TaskAPIHandler     api.TaskAPI
}

func main() {
	cfg := config.Load()

	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Recovery())

	// Select the storage driver by configuration (see ADR-0004).
	var store db.Storage
	var err error
	switch cfg.DBDriver {
	case "postgres":
		store, err = db.NewPostgresStorage(cfg.DatabaseURL)
		if err != nil {
			panic(err)
		}
	default: // "file"
		store, err = filebased.InitDBPath(cfg.FileDBPath)
		if err != nil {
			panic(err)
		}
	}

	router = RunServer(router, store, cfg)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		fmt.Printf("Server is running on port %s\n", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()

	// Wait for an interrupt, then drain in-flight requests and release
	// the storage before exiting.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
	if err := store.CloseDB(); err != nil {
		slog.Error("closing storage failed", "error", err)
	}
}

// requestLogger emits one structured log line per request, replacing the
// custom Gin formatter.
func requestLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		slog.Info("http request",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"status", ctx.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"errors", ctx.Errors.String(),
		)
	}
}

// RunServer wires the storage, services and handlers onto the router.
// A nil cfg falls back to development defaults, which is what the tests
// use.
func RunServer(gin *gin.Engine, store db.Storage, cfg *config.Config) *gin.Engine {
	if cfg == nil {
		cfg = config.Defaults()
	}
	model.JwtKey = []byte(cfg.JwtSecret)

	gin.Use(requestLogger())

	userRepo := repo.NewUserRepo(store)
	categoryRepo := repo.NewCategoryRepo(store)
	taskRepo := repo.NewTaskRepo(store)

	userService := service.NewUserService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	taskService := service.NewTaskService(taskRepo)

	userAPIHandler := api.NewUserAPI(userService, cfg.CookieDomain, cfg.CookieSecure)
	categoryAPIHandler := api.NewCategoryAPI(categoryService)
	taskAPIHandler := api.NewTaskAPI(taskService)

	apiHandler := APIHandler{
		UserAPIHandler:     userAPIHandler,
		CategoryAPIHandler: categoryAPIHandler,
		TaskAPIHandler:     taskAPIHandler,
	}

	user := gin.Group("/api/v1/user")
	{
		user.POST("/register", apiHandler.UserAPIHandler.Register)
		user.POST("/login", apiHandler.UserAPIHandler.Login)
		user.Use(middleware.Auth())
		user.GET("/tasks", apiHandler.UserAPIHandler.GetUserTaskCategory)
	}

	task := gin.Group("/api/v1/task")
	{
		task.Use(middleware.Auth())
		task.POST("/add", apiHandler.TaskAPIHandler.AddTask)
		task.GET("/get/:id", apiHandler.TaskAPIHandler.GetTaskByID)
		task.PUT("/update/:id", apiHandler.TaskAPIHandler.UpdateTask)
		task.DELETE("/delete/:id", apiHandler.TaskAPIHandler.DeleteTask)
		task.GET("/list", apiHandler.TaskAPIHandler.GetTaskList)
		task.GET("/category/:id", apiHandler.TaskAPIHandler.GetTaskListByCategory)
	}

	category := gin.Group("/api/v1/category")
	{
		category.Use(middleware.Auth())
		category.POST("/add", apiHandler.CategoryAPIHandler.AddCategory)
		category.GET("/get/:id", apiHandler.CategoryAPIHandler.GetCategoryByID)
		category.PUT("/update/:id", apiHandler.CategoryAPIHandler.UpdateCategory)
		category.DELETE("/delete/:id", apiHandler.CategoryAPIHandler.DeleteCategory)
		category.GET("/list", apiHandler.CategoryAPIHandler.GetCategoryList)
	}

	return gin
}
