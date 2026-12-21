package model

import "time"

type Category struct {
	ID   int    `gorm:"primaryKey" json:"id"`
	Name string `json:"name" binding:"required"`
}

type User struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Fullname  string    `json:"fullname" gorm:"type:varchar(255);"`
	Email     string    `json:"email" gorm:"type:varchar(255);not null;uniqueIndex"`
	Password  string    `json:"password" gorm:"type:varchar(255);not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserLogin struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserRegister struct {
	Fullname string `json:"fullname" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Task struct {
	ID              int        `gorm:"primaryKey" json:"id"`
	Title           string     `json:"title" binding:"required"`
	Deadline        string     `json:"deadline" binding:"required,datetime=2006-01-02"`
	Priority        int        `json:"priority" binding:"min=1,max=5"`
	Status          string     `json:"status"` // normalized + validated by internal/domain
	CategoryID      int        `json:"category_id"`
	UserID          int        `json:"user_id"`
	EstimateMinutes int        `json:"estimate_minutes"` // study time the planner schedules
	Version         int        `json:"version"`          // bumped on every update, for conflict detection
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

type TaskCategory struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
}

type UserTaskCategory struct {
	ID       int    `json:"id"`
	Fullname string `json:"fullname"`
	Email    string `json:"email"`
	Task     string `json:"task"`
	Deadline string `json:"deadline"`
	Priority int    `json:"priority"`
	Status   string `json:"status"`
	Category string `json:"category"`
}

// TaskStats is the analytics payload served by GET /task/stats. All
// numbers are computed from one user's tasks.
type TaskStats struct {
	TotalTasks           int            `json:"total_tasks"`
	ByStatus             map[string]int `json:"by_status"`
	Overdue              int            `json:"overdue"`
	CompletionRate7d     float64        `json:"completion_rate_7d"`
	CompletionRate30d    float64        `json:"completion_rate_30d"`
	PriorityDistribution map[int]int    `json:"priority_distribution"`
}

type Credential struct {
	Host         string
	Username     string
	Password     string
	DatabaseName string
	Port         int
	Schema       string
}
