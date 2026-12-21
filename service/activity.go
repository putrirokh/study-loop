package service

import (
	"github.com/putrirokh/study-loop/model"
	repo "github.com/putrirokh/study-loop/repository"
)

// ActivityService reads the audit trail; writes go through it too, via
// the task and category services that receive it as a collaborator.
type ActivityService interface {
	Append(entry model.ActivityLog) error
	List(userID int, limit int) ([]model.ActivityLog, error)
}

type activityService struct {
	repo repo.ActivityRepository
}

func NewActivityService(r repo.ActivityRepository) ActivityService {
	return &activityService{r}
}

func (s *activityService) Append(entry model.ActivityLog) error {
	return s.repo.Append(entry)
}

func (s *activityService) List(userID int, limit int) ([]model.ActivityLog, error) {
	return s.repo.List(userID, limit)
}
