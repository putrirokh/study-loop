package main_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	main "github.com/putrirokh/study-loop"
	"github.com/putrirokh/study-loop/db/filebased"
	"github.com/putrirokh/study-loop/internal/events"
	"github.com/putrirokh/study-loop/middleware"
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
	"github.com/putrirokh/study-loop/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/bcrypt"
)

func SetCookie(mux *gin.Engine) *http.Cookie {
	login := model.UserLogin{
		Email:    "test@mail.com",
		Password: "testing123",
	}

	body, _ := json.Marshal(login)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/v1/user/login", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(w, r)

	var cookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "session_token" {
			cookie = c
		}
	}

	return cookie
}

// api -> service -> repository -> db

// testDBPath keeps the suite on its own bbolt file so it never wipes
// a manually-run server's database, and both can run simultaneously.
const testDBPath = "test-study.db"

var _ = Describe("Task Tracker Plus", Ordered, func() {
	var apiServer *gin.Engine

	var userRepo repo.UserRepository
	var categoryRepo repo.CategoryRepository
	var taskRepo repo.TaskRepository

	var userService service.UserService
	var categoryService service.CategoryService
	var taskService service.TaskService

	var insertCategories []model.Category
	var insertTasks []model.Task

	var expectedUserTask []model.UserTaskCategory

	var err error

	var filebasedDb *filebased.Data

	AfterEach(func() {
		filebasedDb.DB.Close()
	})

	BeforeEach(func() {
		gin.SetMode(gin.ReleaseMode) //release

		os.Remove(testDBPath)

		filebasedDb, err = filebased.InitDBPath(testDBPath)

		Expect(err).ShouldNot(HaveOccurred())

		// _, err = db.Connect(&dbCredential)
		Expect(err).ShouldNot(HaveOccurred())

		// Repositories must be created before the services that wrap them,
		// otherwise the services keep pointing at the previous spec's
		// already-closed database.
		userRepo = repo.NewUserRepo(filebasedDb)
		categoryRepo = repo.NewCategoryRepo(filebasedDb)
		taskRepo = repo.NewTaskRepo(filebasedDb)
		activityRepo := repo.NewActivityRepo(filebasedDb)

		userService = service.NewUserService(userRepo)
		activityService := service.NewActivityService(activityRepo)
		hub := events.New()
		categoryService = service.NewCategoryService(categoryRepo, activityService, hub)
		taskService = service.NewTaskService(taskRepo, activityService, hub)

		Expect(err).ShouldNot(HaveOccurred())

		apiServer = gin.New()
		apiServer = main.RunServer(apiServer, filebasedDb, nil)

		expectedUserTask = []model.UserTaskCategory{
			{
				ID:       1,
				Fullname: "test",
				Email:    "test@mail.com",
				Task:     "Task 1",
				Deadline: "2023-05-30",
				Priority: 2,
				Status:   "In Progress",
				Category: "Category 1",
			},
			{
				ID:       1,
				Fullname: "test",
				Email:    "test@mail.com",
				Task:     "Task 2",
				Deadline: "2023-06-01",
				Priority: 1,
				Status:   "Completed",
				Category: "Category 2",
			},
			{
				ID:       1,
				Fullname: "test",
				Email:    "test@mail.com",
				Task:     "Task 5",
				Deadline: "2023-06-07",
				Priority: 5,
				Status:   "In Progress",
				Category: "Category 3",
			},
		}

		// Init test data:
		insertCategories = []model.Category{
			{ID: 1, Name: "Category 1"},
			{ID: 2, Name: "Category 2"},
			{ID: 3, Name: "Category 3"},
			{ID: 4, Name: "Category 4"},
			{ID: 5, Name: "Category 5"},
		}

		for _, v := range insertCategories {
			err := categoryRepo.Store(&v)
			Expect(err).ShouldNot(HaveOccurred())
		}

		insertTasks = []model.Task{
			{
				ID:         1,
				Title:      "Task 1",
				Deadline:   "2023-05-30",
				Priority:   2,
				Status:     "In Progress",
				CategoryID: 1,
				// Owned by the registered test user so API ownership checks
				// pass when operating on it with that user's session.
				UserID: 1,
			},
			{
				ID:         2,
				Title:      "Task 2",
				Deadline:   "2023-06-01",
				Priority:   1,
				Status:     "Completed",
				CategoryID: 2,
				UserID:     1,
			},
			{
				ID:         3,
				Title:      "Task 3",
				Deadline:   "2023-06-02",
				Priority:   4,
				Status:     "Completed",
				CategoryID: 1,
				UserID:     3,
			},
			{
				ID:         4,
				Title:      "Task 4",
				Deadline:   "2023-06-02",
				Priority:   3,
				Status:     "Completed",
				CategoryID: 1,
				UserID:     4,
			},
			{
				ID:         5,
				Title:      "Task 5",
				Deadline:   "2023-06-07",
				Priority:   5,
				Status:     "In Progress",
				CategoryID: 3,
				UserID:     1,
			},
		}

		for _, v := range insertTasks {
			err := taskRepo.Store(&v)
			Expect(err).ShouldNot(HaveOccurred())
		}

		reqRegister := model.UserRegister{
			Fullname: "test",
			Email:    "test@mail.com",
			Password: "testing123",
		}

		reqBody, _ := json.Marshal(reqRegister)

		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/v1/user/register", bytes.NewReader(reqBody))
		r.Header.Set("Content-Type", "application/json")
		apiServer.ServeHTTP(w, r)

		Expect(w.Result().StatusCode).To(Equal(http.StatusCreated))
	})

	Describe("Auth Middleware", func() {
		var (
			router *gin.Engine
			w      *httptest.ResponseRecorder
		)

		BeforeEach(func() {
			router = gin.Default()
			w = httptest.NewRecorder()
		})

		When("valid token is provided", func() {
			It("should set user ID in context and call next middleware", func() {
				claims := &model.Claims{UserID: 123}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				signedToken, _ := token.SignedString(model.JwtKey)
				req, _ := http.NewRequest(http.MethodGet, "/", nil)
				req.AddCookie(&http.Cookie{Name: "session_token", Value: signedToken})

				router.Use(middleware.Auth())
				router.GET("/", func(ctx *gin.Context) {
					userID := ctx.MustGet("id").(int)
					Expect(userID).To(Equal(123))
				})

				router.ServeHTTP(w, req)
				Expect(w.Code).To(Equal(http.StatusOK))
			})
		})

		When("session token is missing", func() {
			It("should return unauthorized error response", func() {
				req, _ := http.NewRequest(http.MethodGet, "/", nil)

				router.Use(middleware.Auth())

				router.ServeHTTP(w, req)
				Expect(w.Code).To(Equal(http.StatusSeeOther))
			})
		})

		When("session token is invalid", func() {
			It("should return unauthorized error response", func() {
				req, _ := http.NewRequest(http.MethodGet, "/", nil)
				req.AddCookie(&http.Cookie{Name: "session_token", Value: "invalid_token"})

				router.Use(middleware.Auth())

				router.ServeHTTP(w, req)
				Expect(w.Code).To(Equal(http.StatusBadRequest))
			})
		})
	})

	Describe("Repository", func() {
		Describe("User", func() {
			When("fetching a single user data by email from users table in the database", func() {
				It("should return a single task data", func() {
					expectUser := model.User{
						Fullname: "test",
						Email:    "test@mail.com",
						Password: "testing123",
					}

					resUser, err := userRepo.GetUserByEmail("test@mail.com")
					Expect(err).ShouldNot(HaveOccurred())
					Expect(resUser.Fullname).To(Equal(expectUser.Fullname))
					Expect(resUser.Email).To(Equal(expectUser.Email))
					// Passwords are bcrypt-hashed at rest (ADR-0002); verify
					// the stored hash corresponds to the registration password.
					Expect(bcrypt.CompareHashAndPassword([]byte(resUser.Password), []byte(expectUser.Password))).To(Succeed())
				})
			})

			When("retrieving user task categories from user repository", func() {
				It("should return the expected user task categories", func() {
					resUserTask, err := userRepo.GetUserTaskCategory(1)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(resUserTask).To(Equal(expectedUserTask))
				})
			})
		})

		Describe("Task", func() {
			When("updating a category with valid ID and new category data", func() {
				It("should update the existing category with the new category data", func() {
					newCategory := model.Category{
						ID:   1,
						Name: "Updated with Repository Category 1",
					}
					err = categoryRepo.Update(1, newCategory)
					Expect(err).ShouldNot(HaveOccurred())

					result, err := categoryRepo.GetByID(1)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(result.Name).To(Equal(newCategory.Name))

					Expect(err).ShouldNot(HaveOccurred())
				})
			})

			When("deleting a category with a valid category ID", func() {
				It("should delete the category from the database without returning an error", func() {
					err = categoryRepo.Delete(2)
					Expect(err).ShouldNot(HaveOccurred())

					result, err := categoryRepo.GetByID(2)
					Expect(err.Error()).To(Equal("record not found"))
					Expect(result).To(BeNil())
				})
			})

			When("retrieving the list of categories from the database", func() {
				It("should return the list of categories without any errors and the list should contain the expected number of categories", func() {
					results, err := categoryRepo.GetList()
					Expect(err).ShouldNot(HaveOccurred())
					Expect(results).To(HaveLen(5))

					Expect(results).To(Equal(insertCategories))
				})
			})

		})

		Describe("Task", func() {
			When("updating task data in tasks table in the database", func() {
				It("should update the existing task data in tasks table in the database", func() {
					newTask := model.Task{
						ID:         1,
						Title:      "Updated with Repository Task 1",
						Deadline:   "2023-05-30",
						Priority:   2,
						CategoryID: 1,
						Status:     "In Progress",
					}
					err = taskRepo.Update(&newTask)
					Expect(err).ShouldNot(HaveOccurred())

					result, err := taskRepo.GetByID(1)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(result.Title).To(Equal(newTask.Title))
					Expect(result.Deadline).To(Equal(newTask.Deadline))
					Expect(result.Priority).To(Equal(newTask.Priority))
					Expect(result.CategoryID).To(Equal(newTask.CategoryID))
					Expect(result.Status).To(Equal(newTask.Status))
				})
			})

			When("deleting a task with a valid task ID from the database", func() {
				It("should delete the task without any errors", func() {
					err = taskRepo.Delete(2)
					Expect(err).ShouldNot(HaveOccurred())

					result, err := taskRepo.GetByID(2)
					Expect(err.Error()).To(Equal("record not found"))
					Expect(result).To(BeNil())
				})
			})

			When("retrieving the list of tasks from the database", func() {
				It("should return only the requested user's tasks", func() {
					// Tasks are session-scoped (ADR-0003); user 1 owns
					// fixture tasks 1, 2 and 5.
					results, err := taskRepo.GetList(1)
					Expect(err).ShouldNot(HaveOccurred())
					Expect(results).To(Equal([]model.Task{insertTasks[0], insertTasks[1], insertTasks[4]}))
				})
			})

			When("retrieving the list of tasks for a specific category from the database", func() {
				It("should return the requested user's tasks in the category", func() {
					taskCategory, err := taskRepo.GetTaskCategory(1, 1)
					Expect(err).ShouldNot(HaveOccurred())

					Expect(taskCategory).To(Equal([]model.TaskCategory{
						{ID: 1, Title: "Task 1", Category: "Category 1"},
					}))
				})
			})

		})
	})

	Describe("Service", func() {
		Describe("User Service", func() {
			Describe("Login", func() {
				When("", func() {
					It("", func() {
						user := model.User{
							Fullname: "test",
							Email:    "test@mail.com",
							Password: "testing123",
						}
						_, err := userService.Login(&user)
						Expect(err).ShouldNot(HaveOccurred())
					})
				})
			})
			Describe("GetUserTaskCategory", func() {
				When("retrieving user task categories from user repository", func() {
					It("should return the expected user task categories", func() {
						resUserTask, err := userService.GetUserTaskCategory(1)
						Expect(err).ShouldNot(HaveOccurred())
						Expect(resUserTask).To(Equal(expectedUserTask))
					})
				})
			})
		})

		Describe("Category Service", func() {
			Describe("Update", func() {
				When("updating a category in the database", func() {
					It("should update the category without any errors", func() {
						category := model.Category{
							ID:   1,
							Name: "Updated with Service Category 1",
						}

						err := categoryService.Update(1, 1, category)
						Expect(err).ShouldNot(HaveOccurred())
					})
				})
			})

			Describe("Delete", func() {
				When("deleting a category from the database", func() {
					It("should delete the category without any errors", func() {
						err := categoryService.Delete(1, 3)
						Expect(err).ShouldNot(HaveOccurred())
					})
				})
			})

			Describe("GetList", func() {
				When("retrieving the list of categories from the database", func() {
					It("should return the list of categories without any errors", func() {
						categories, err := categoryService.GetList()
						Expect(err).ShouldNot(HaveOccurred())
						Expect(categories).To(HaveLen(5))

						Expect(categories).To(Equal(insertCategories))
					})
				})
			})
		})

		Describe("Task Service", func() {
			Describe("Update", func() {
				When("updating a task in the database", func() {
					It("should update the task without any errors", func() {
						task := &model.Task{
							ID:         1,
							Title:      "Updated with Service Task 1",
							Deadline:   "2023-05-30",
							Priority:   5,
							CategoryID: 1,
							Status:     "In Progress",
						}

						err := taskService.Update(1, task)
						Expect(err).ShouldNot(HaveOccurred())
					})
				})
			})

			Describe("Delete", func() {
				When("deleting a task from the database", func() {
					It("should delete the task without any errors", func() {
						err := taskService.Delete(1, 3)
						Expect(err).ShouldNot(HaveOccurred())
					})
				})
			})

			Describe("GetList", func() {
				When("retrieving the list of tasks from the database", func() {
					It("should return only the requested user's tasks", func() {
						tasks, err := taskService.GetList(1)
						Expect(err).ShouldNot(HaveOccurred())
						Expect(tasks).To(Equal([]model.Task{insertTasks[0], insertTasks[1], insertTasks[4]}))
					})
				})
			})

			Describe("GetTaskCategory", func() {
				When("retrieving the category of a task from the database", func() {
					It("should return the user's tasks in the category", func() {
						taskCategories, err := taskService.GetTaskCategory(1, 1)
						Expect(err).ShouldNot(HaveOccurred())
						Expect(taskCategories).To(Equal([]model.TaskCategory{
							{ID: 1, Title: "Task 1", Category: "Category 1"},
						}))
					})
				})
			})
		})
	})

	Describe("API", func() {
		Describe("User API", func() {
			When("send empty email and password with POST method", func() {
				It("should return a bad request", func() {
					loginData := model.UserLogin{
						Email:    "",
						Password: "",
					}

					body, _ := json.Marshal(loginData)
					w := httptest.NewRecorder()
					r := httptest.NewRequest("POST", "/api/v1/user/login", bytes.NewReader(body))
					r.Header.Set("Content-Type", "application/json")

					apiServer.ServeHTTP(w, r)

					errResp := model.ErrorResponse{}
					err := json.Unmarshal(w.Body.Bytes(), &errResp)
					Expect(err).To(BeNil())
					Expect(w.Result().StatusCode).To(Equal(http.StatusBadRequest))
					Expect(errResp.Error).To(Equal("invalid decode json"))
				})
			})

			When("send email and password with POST method", func() {
				It("should return a success", func() {
					loginData := model.UserLogin{
						Email:    "test@mail.com",
						Password: "testing123",
					}
					body, _ := json.Marshal(loginData)
					w := httptest.NewRecorder()
					r := httptest.NewRequest("POST", "/api/v1/user/login", bytes.NewReader(body))
					r.Header.Set("Content-Type", "application/json")
					apiServer.ServeHTTP(w, r)

					var resp = map[string]interface{}{}
					err = json.Unmarshal(w.Body.Bytes(), &resp)
					Expect(err).To(BeNil())
					Expect(w.Result().StatusCode).To(Equal(http.StatusOK))
					Expect(resp["message"]).To(Equal("login success"))
				})
			})

			Describe("GetUserTaskCategory", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("GET", "/api/v1/user/tasks", nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("retrieving user list by task and category", func() {
					It("should return status code 200 and task list", func() {
						r, _ := http.NewRequest("GET", "/api/v1/user/tasks", nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var userTasks []model.UserTaskCategory
						Expect(json.Unmarshal(w.Body.Bytes(), &userTasks)).Should(Succeed())
						Expect(userTasks).To(Equal(expectedUserTask))
					})
				})
			})
		})

		Describe("Category API", func() {
			Describe("UpdateCategory", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						updatedCategory := model.Category{
							ID:   1,
							Name: "Updated with API Category 1",
						}

						requestBody, _ := json.Marshal(updatedCategory)
						r, _ := http.NewRequest("PUT", "/api/v1/category/update/1", bytes.NewReader(requestBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("updating an existing category", func() {
					It("should update the category and return status code 200", func() {
						updatedCategory := model.Category{
							ID:   1,
							Name: "Updated with API Category 1",
						}

						requestBody, _ := json.Marshal(updatedCategory)
						r, _ := http.NewRequest("PUT", "/api/v1/category/update/1", bytes.NewReader(requestBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response model.SuccessResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Message).To(Equal("category update success"))
					})
				})

				When("updating a non-existing category", func() {
					It("should return status code 400", func() {
						updatedCategory := model.Category{
							ID:   1,
							Name: "Updated with API Category 1",
						}

						requestBody, _ := json.Marshal(updatedCategory)
						r, _ := http.NewRequest("PUT", "/api/v1/category/update/abc", bytes.NewReader(requestBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusBadRequest))

						var response model.ErrorResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Error).To(Equal("invalid Category ID"))
					})
				})

				When("sending an invalid request", func() {
					It("should return status code 400", func() {
						reqBody := []byte("invalid request body")

						r, _ := http.NewRequest("PUT", "/api/v1/category/update/1", bytes.NewReader(reqBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusBadRequest))

						var response model.ErrorResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Error).NotTo(BeNil())
					})
				})
			})

			Describe("DeleteCategory", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("DELETE", "/api/v1/category/delete/4", nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("deleting a category", func() {
					It("should delete the category and return status code 200", func() {
						r, _ := http.NewRequest("DELETE", "/api/v1/category/delete/4", nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response model.SuccessResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Message).To(Equal("category delete success"))
					})
				})
			})

			Describe("GetCategoryList", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("GET", "/api/v1/category/list", nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("retrieving the list of categories", func() {
					It("should return the list of categories and status code 200", func() {
						r, _ := http.NewRequest("GET", "/api/v1/category/list", nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response []model.Category
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response).To(Equal(insertCategories))
					})
				})
			})
		})

		Describe("Task API", func() {
			Describe("UpdateTask", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						updatedTask := model.Task{
							ID:         1,
							Title:      "Updated with API Task 1",
							Deadline:   "2023-05-30",
							Priority:   5,
							CategoryID: 1,
							Status:     "In Progress",
						}
						reqBody, _ := json.Marshal(updatedTask)

						r, _ := http.NewRequest("PUT", fmt.Sprintf("/api/v1/task/update/%d", 1), bytes.NewReader(reqBody))
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("updating existing task", func() {
					It("should return status code 200", func() {
						updatedTask := model.Task{
							ID:         1,
							Title:      "Updated with API Task 1",
							Deadline:   "2023-05-30",
							Priority:   5,
							CategoryID: 1,
							Status:     "In Progress",
						}
						reqBody, _ := json.Marshal(updatedTask)

						r, _ := http.NewRequest("PUT", fmt.Sprintf("/api/v1/task/update/%d", 1), bytes.NewReader(reqBody))
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response model.SuccessResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Message).To(Equal("update task success"))
					})
				})

				When("sending invalid request", func() {
					It("should return status code 400", func() {
						reqBody := []byte("invalid request body")
						r, _ := http.NewRequest("PUT", "/api/v1/task/update/1", bytes.NewReader(reqBody))
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)

						Expect(w.Code).To(Equal(http.StatusBadRequest))

						var response model.ErrorResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Error).NotTo(BeNil())
					})
				})
			})

			Describe("DeleteTask", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/task/delete/%d", 1), nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("deleting existing task", func() {
					It("should return status code 200", func() {
						r, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/task/delete/%d", 1), nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response model.SuccessResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Message).To(Equal("delete task success"))
					})
				})

				When("deleting non-existing task", func() {
					It("should return status code 400", func() {
						taskID := "abc"
						r, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/v1/task/delete/%s", taskID), nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusBadRequest))

						var response model.ErrorResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response.Error).To(Equal("Invalid task ID"))
					})
				})
			})

			Describe("GetTaskList", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("GET", "/api/v1/task/list", nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("retrieving task list", func() {
					It("should return status code 200 and the user's task list", func() {
						r, _ := http.NewRequest("GET", "/api/v1/task/list", nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response []model.Task
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						// The session user (ID 1) owns tasks 1, 2 and 5.
						Expect(response).To(Equal([]model.Task{insertTasks[0], insertTasks[1], insertTasks[4]}))
					})
				})
			})

			Describe("GetTaskListByCategory", func() {
				When("sending without cookie", func() {
					It("should return status code 401", func() {
						r, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/task/category/%d", 1), nil)
						w := httptest.NewRecorder()
						r.Header.Set("Content-Type", "application/json")
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusUnauthorized))
					})
				})

				When("retrieving task list by category", func() {
					It("should return status code 200 and the user's task list", func() {
						r, _ := http.NewRequest("GET", fmt.Sprintf("/api/v1/task/category/%d", 1), nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var response []model.TaskCategory
						Expect(json.Unmarshal(w.Body.Bytes(), &response)).Should(Succeed())
						Expect(response).To(Equal([]model.TaskCategory{
							{ID: 1, Title: "Task 1", Category: "Category 1"},
						}))
					})
				})
			})
		})

		Describe("Product API", func() {
			Describe("Stats", func() {
				When("requesting stats for the session user", func() {
					It("should return computed task statistics", func() {
						r, _ := http.NewRequest("GET", "/api/v1/task/stats", nil)
						w := httptest.NewRecorder()

						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var stats model.TaskStats
						Expect(json.Unmarshal(w.Body.Bytes(), &stats)).Should(Succeed())
						// Session user 1 owns tasks 1, 2 and 5.
						Expect(stats.TotalTasks).To(Equal(3))
						Expect(stats.ByStatus).To(Equal(map[string]int{"In Progress": 2, "Completed": 1}))
						// All fixture deadlines are in the past; task 2 is completed.
						Expect(stats.Overdue).To(Equal(2))
						Expect(stats.PriorityDistribution).To(Equal(map[int]int{2: 1, 1: 1, 5: 1}))
						Expect(stats.CompletionRate7d).To(Equal(0.0))
					})
				})
			})

			Describe("Planner", func() {
				When("generating a study plan", func() {
					It("should schedule unfinished future-deadline tasks and persist the blocks", func() {
						// Fixture deadlines are all in the past; add one
						// task the planner can actually schedule. It gets
						// auto-assigned ID 6 (after fixture tasks 1-5).
						newTask := model.Task{
							Title:           "Planner task",
							Deadline:        "2027-01-31",
							Priority:        3,
							Status:          "In Progress",
							CategoryID:      1,
							EstimateMinutes: 90,
						}
						reqBody, _ := json.Marshal(newTask)
						r, _ := http.NewRequest("POST", "/api/v1/task/add", bytes.NewReader(reqBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()
						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						planBody := []byte(`{"daily_minutes": 60, "days": 30}`)
						r, _ = http.NewRequest("POST", "/api/v1/task/planner/generate", bytes.NewReader(planBody))
						r.Header.Set("Content-Type", "application/json")
						w = httptest.NewRecorder()
						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var resp model.PlannerResponse
						Expect(json.Unmarshal(w.Body.Bytes(), &resp)).Should(Succeed())

						// 90 minutes at 60 minutes/day splits into two blocks.
						minutesForNew := 0
						blocksForNew := 0
						for _, b := range resp.Blocks {
							if b.TaskID == 6 {
								minutesForNew += b.Minutes
								blocksForNew++
							}
						}
						Expect(minutesForNew).To(Equal(90))
						Expect(blocksForNew).To(BeNumerically(">=", 2))
						// Past-deadline fixture tasks are reported, not dropped.
						Expect(resp.UnplannedTaskIDs).To(ContainElements(1, 5))
						Expect(resp.UnplannedTaskIDs).ToNot(ContainElement(6))

						// The plan replaced whatever was stored before.
						r, _ = http.NewRequest("GET", "/api/v1/task/planner/blocks", nil)
						w = httptest.NewRecorder()
						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var stored []model.StudyBlock
						Expect(json.Unmarshal(w.Body.Bytes(), &stored)).Should(Succeed())
						storedMinutes := 0
						for _, b := range stored {
							if b.TaskID == 6 {
								storedMinutes += b.Minutes
							}
						}
						Expect(storedMinutes).To(Equal(90))
					})
				})
			})

			Describe("Activity", func() {
				When("updating a task", func() {
					It("should record an audit entry", func() {
						updatedTask := model.Task{
							ID:         1,
							Title:      "Audited update",
							Deadline:   "2023-05-30",
							Priority:   5,
							CategoryID: 1,
							Status:     "In Progress",
						}
						reqBody, _ := json.Marshal(updatedTask)
						r, _ := http.NewRequest("PUT", "/api/v1/task/update/1", bytes.NewReader(reqBody))
						r.Header.Set("Content-Type", "application/json")
						w := httptest.NewRecorder()
						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						r, _ = http.NewRequest("GET", "/api/v1/activity/list", nil)
						w = httptest.NewRecorder()
						r.AddCookie(SetCookie(apiServer))
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))

						var logs []model.ActivityLog
						Expect(json.Unmarshal(w.Body.Bytes(), &logs)).Should(Succeed())
						Expect(logs).ToNot(BeEmpty())
						// Newest first: the update we just made.
						Expect(logs[0].UserID).To(Equal(1))
						Expect(logs[0].Entity).To(Equal("task"))
						Expect(logs[0].EntityID).To(Equal(1))
						Expect(logs[0].Action).To(Equal("updated"))
						Expect(logs[0].Detail).To(ContainSubstring("Audited update"))
					})
				})
			})

			Describe("Web UI", func() {
				formPost := func(path, body string) *httptest.ResponseRecorder {
					r, _ := http.NewRequest("POST", path, strings.NewReader(body))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					w := httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					return w
				}

				When("opening the login page", func() {
					It("should render the sign-in page", func() {
						r, _ := http.NewRequest("GET", "/login", nil)
						w := httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("StudyLoop"))
					})
				})

				When("submitting the login form", func() {
					It("should set the session cookie and redirect to the dashboard", func() {
						w := formPost("/login", "email=test@mail.com&password=testing123")
						Expect(w.Code).To(Equal(http.StatusSeeOther))
						Expect(w.Header().Get("Location")).To(Equal("/"))
						hasSession := false
						for _, c := range w.Result().Cookies() {
							if c.Name == "session_token" && c.Value != "" {
								hasSession = true
							}
						}
						Expect(hasSession).To(BeTrue())
					})
				})

				When("visiting the dashboard without a session", func() {
					It("should redirect to the login page", func() {
						r, _ := http.NewRequest("GET", "/", nil)
						w := httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusSeeOther))
						Expect(w.Header().Get("Location")).To(Equal("/login"))
					})
				})

				When("using the dashboard with a session", func() {
					It("should render pages and accept task form submissions", func() {
						cookie := SetCookie(apiServer)

						r, _ := http.NewRequest("GET", "/", nil)
						r.AddCookie(cookie)
						w := httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("Task 1"))

						// Add a task through the form fragment.
						r, _ = http.NewRequest("POST", "/app/tasks", strings.NewReader(
							"title=UI+task&deadline=2027-02-01&priority=4&category_id=1&estimate_minutes=45"))
						r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						r.AddCookie(cookie)
						w = httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("UI task"))
						// Regression guard: a form-created task must have a
						// real status — badge "todo" and a working Start
						// button, not an empty badge with no actions.
						Expect(w.Body.String()).To(ContainSubstring("badge todo"))
						Expect(w.Body.String()).To(ContainSubstring("/app/tasks/6/start"))

						// Complete fixture task 1 through the row button.
						r, _ = http.NewRequest("POST", "/app/tasks/1/complete", nil)
						r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						r.AddCookie(cookie)
						w = httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("Completed"))

						// The completed filter now shows task 1.
						r, _ = http.NewRequest("GET", "/app/tasks?status=completed", nil)
						r.AddCookie(cookie)
						w = httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("Task 1"))
					})
				})
			})

			Describe("Events", func() {
				It("should push a refresh event to open streams when a task changes", func() {
					cookie := SetCookie(apiServer)

					req, _ := http.NewRequest("GET", "/api/v1/events", nil)
					req.AddCookie(cookie)
					streamCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer cancel()
					req = req.WithContext(streamCtx)

					w := httptest.NewRecorder()
					streamDone := make(chan struct{})
					go func() {
						defer close(streamDone)
						apiServer.ServeHTTP(w, req)
					}()

					// Give the stream a moment to subscribe, then mutate.
					time.Sleep(200 * time.Millisecond)

					taskBody := `{"title":"SSE task","deadline":"2027-02-01","priority":3,"status":"todo","category_id":1}`
					r, _ := http.NewRequest("POST", "/api/v1/task/add", strings.NewReader(taskBody))
					r.Header.Set("Content-Type", "application/json")
					r.AddCookie(cookie)
					ww := httptest.NewRecorder()
					apiServer.ServeHTTP(ww, r)
					Expect(ww.Code).To(Equal(http.StatusOK))

					select {
					case <-streamDone:
						// handler returned early
					case <-streamCtx.Done():
						// timeout — either way, inspect what we received
					}
					Expect(w.Body.String()).To(ContainSubstring("event: refresh"))
				})
			})

			Describe("Task editing", func() {
				It("should open a prefilled edit form and save field changes", func() {
					cookie := SetCookie(apiServer)

					r, _ := http.NewRequest("GET", "/app/tasks/1/edit", nil)
					r.AddCookie(cookie)
					w := httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring(`value="Task 1"`))

					r, _ = http.NewRequest("POST", "/app/tasks/1/update",
						strings.NewReader("title=Renamed+task&deadline=2023-06-15&priority=4&category_id=2&estimate_minutes=45"))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					r.AddCookie(cookie)
					w = httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring("Renamed task"))
				})

				It("should restart an in-progress task back to todo", func() {
					cookie := SetCookie(apiServer)

					r, _ := http.NewRequest("POST", "/app/tasks/1/restart", nil)
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					r.AddCookie(cookie)
					w := httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring("badge todo"))
					Expect(w.Body.String()).To(ContainSubstring("Start"))
				})
			})

			Describe("Planner start date", func() {
				When("the start date is in the past", func() {
					It("should reject it with a clear message", func() {
						cookie := SetCookie(apiServer)

						r, _ := http.NewRequest("POST", "/app/planner",
							strings.NewReader("daily_minutes=60&days=14&start_date=2020-01-01"))
						r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
						r.AddCookie(cookie)
						w := httptest.NewRecorder()
						apiServer.ServeHTTP(w, r)
						Expect(w.Code).To(Equal(http.StatusOK))
						Expect(w.Body.String()).To(ContainSubstring("Start date must be today or later"))
					})
				})
			})

			Describe("Category management", func() {
				It("should create, rename and delete categories from the UI", func() {
					cookie := SetCookie(apiServer)

					r, _ := http.NewRequest("GET", "/categories", nil)
					r.AddCookie(cookie)
					w := httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring("Add a category"))

					r, _ = http.NewRequest("POST", "/app/categories", strings.NewReader("name=Exams"))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					r.AddCookie(cookie)
					w = httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring("Exams"))

					r, _ = http.NewRequest("POST", "/app/categories/1/rename", strings.NewReader("name=Finals"))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					r.AddCookie(cookie)
					w = httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring("Finals"))

					r, _ = http.NewRequest("POST", "/app/categories/1/delete", nil)
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					r.AddCookie(cookie)
					w = httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					// Only the renamed category disappears; the other fixture
					// categories stay.
					Expect(w.Body.String()).To(ContainSubstring("Category 2"))
					Expect(w.Body.String()).ToNot(ContainSubstring("Finals"))
				})
			})

			Describe("Activity page", func() {
				It("should render with a chosen limit", func() {
					cookie := SetCookie(apiServer)

					r, _ := http.NewRequest("GET", "/activity?limit=25", nil)
					r.AddCookie(cookie)
					w := httptest.NewRecorder()
					apiServer.ServeHTTP(w, r)
					Expect(w.Code).To(Equal(http.StatusOK))
					Expect(w.Body.String()).To(ContainSubstring(`value="25" selected`))
					Expect(w.Body.String()).To(ContainSubstring("Back to dashboard"))
				})
			})
		})
	})
})
