package repository

import (
	"github.com/putrirokh/study-loop/db"
	"github.com/putrirokh/study-loop/model"
)

type ActivityRepository interface {
	Append(entry model.ActivityLog) error
	List(userID int, limit int) ([]model.ActivityLog, error)
}

type activityRepository struct {
	store db.Storage
}

func NewActivityRepo(store db.Storage) *activityRepository {
	return &activityRepository{store}
}

func (r *activityRepository) Append(entry model.ActivityLog) error {
	return r.store.AppendActivity(entry)
}

func (r *activityRepository) List(userID int, limit int) ([]model.ActivityLog, error) {
	return r.store.GetActivity(userID, limit)
}
