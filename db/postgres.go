package db

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/putrirokh/study-loop/model"
)

// PostgresStorage implements db.Storage on PostgreSQL via GORM.
var _ Storage = (*PostgresStorage)(nil)

type PostgresStorage struct {
	DB *gorm.DB
}

// NewPostgresStorage connects to the given DSN and migrates the schema.
func NewPostgresStorage(dsn string) (*PostgresStorage, error) {
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	if err := gormDB.AutoMigrate(&model.User{}, &model.Category{}, &model.Task{}, &model.StudyBlock{}, &model.ActivityLog{}); err != nil {
		return nil, fmt.Errorf("automigrate schema: %w", err)
	}

	return &PostgresStorage{DB: gormDB}, nil
}

func (p *PostgresStorage) GetUserByEmail(email string) (model.User, error) {
	var user model.User
	err := p.DB.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Mirror the file driver: an empty user, no error.
		return model.User{}, nil
	}
	return user, err
}

func (p *PostgresStorage) GetUserByID(id int) (model.User, error) {
	var user model.User
	err := p.DB.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, ErrRecordNotFound
	}
	return user, err
}

func (p *PostgresStorage) GetUsers() ([]model.User, error) {
	var users []model.User
	err := p.DB.Order("id").Find(&users).Error
	return users, err
}

func (p *PostgresStorage) CreateUser(user model.User) (model.User, error) {
	if err := p.DB.Create(&user).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (p *PostgresStorage) GetUserTaskCategory(userID int) ([]model.UserTaskCategory, error) {
	var rows []model.UserTaskCategory
	err := p.DB.Raw(`
		SELECT u.id, u.fullname, u.email,
		       t.title AS task, t.deadline, t.priority, t.status,
		       c.name AS category
		FROM users u
		JOIN tasks t ON t.user_id = u.id
		JOIN categories c ON c.id = t.category_id
		WHERE u.id = ?
		ORDER BY t.id`, userID).Scan(&rows).Error
	return rows, err
}

func (p *PostgresStorage) StoreTask(task model.Task) error {
	// ID 0 lets the sequence assign one; an explicit ID inserts as given.
	return p.DB.Create(&task).Error
}

func (p *PostgresStorage) UpdateTask(id int, task model.Task) error {
	task.ID = id
	res := p.DB.Save(&task)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (p *PostgresStorage) DeleteTask(id int) error {
	res := p.DB.Delete(&model.Task{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (p *PostgresStorage) GetTaskByID(id int) (*model.Task, error) {
	var task model.Task
	err := p.DB.First(&task, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (p *PostgresStorage) GetTasks(userID int) ([]model.Task, error) {
	var tasks []model.Task
	err := p.DB.Order("id").Find(&tasks, "user_id = ?", userID).Error
	return tasks, err
}

func (p *PostgresStorage) GetTaskListByCategory(categoryID int, userID int) ([]model.TaskCategory, error) {
	category, err := p.GetCategoryByID(categoryID)
	if err != nil {
		return nil, fmt.Errorf("error fetching category: %w", err)
	}

	var rows []model.TaskCategory
	err = p.DB.Raw(`
		SELECT id, title, ? AS category
		FROM tasks
		WHERE category_id = ? AND user_id = ?
		ORDER BY id`, category.Name, categoryID, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no tasks found for category ID: %d", categoryID)
	}
	return rows, nil
}

func (p *PostgresStorage) StoreCategory(category model.Category) error {
	return p.DB.Create(&category).Error
}

func (p *PostgresStorage) UpdateCategory(id int, category model.Category) error {
	category.ID = id
	res := p.DB.Save(&category)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (p *PostgresStorage) DeleteCategory(id int) error {
	res := p.DB.Delete(&model.Category{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (p *PostgresStorage) GetCategoryByID(id int) (*model.Category, error) {
	var category model.Category
	err := p.DB.First(&category, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (p *PostgresStorage) GetCategories() ([]model.Category, error) {
	var categories []model.Category
	err := p.DB.Order("id").Find(&categories).Error
	return categories, err
}

// ReplaceStudyBlocks deletes the user's previous schedule and inserts
// the new blocks in one transaction.
func (p *PostgresStorage) ReplaceStudyBlocks(userID int, blocks []model.StudyBlock) error {
	return p.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.StudyBlock{}).Error; err != nil {
			return err
		}
		for i := range blocks {
			blocks[i].ID = 0
			blocks[i].UserID = userID
			if err := tx.Create(&blocks[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *PostgresStorage) GetStudyBlocks(userID int) ([]model.StudyBlock, error) {
	var blocks []model.StudyBlock
	err := p.DB.Where("user_id = ?", userID).Order("date, id").Find(&blocks).Error
	return blocks, err
}

func (p *PostgresStorage) AppendActivity(entry model.ActivityLog) error {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	return p.DB.Create(&entry).Error
}

func (p *PostgresStorage) GetActivity(userID int, limit int) ([]model.ActivityLog, error) {
	if limit <= 0 {
		limit = 50
	}
	var out []model.ActivityLog
	err := p.DB.Where("user_id = ?", userID).Order("id desc").Limit(limit).Find(&out).Error
	return out, err
}

func (p *PostgresStorage) CloseDB() error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
