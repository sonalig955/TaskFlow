package service

import (
	"errors"
	models "taskflow/model"
	"taskflow/repository"
	"time"
)


type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) Create(task models.Task) error{
	if task.Title == "" {
		return errors.New("title is required")
	}
	if task.Priority == "" {
		return errors.New("priority is required")
	}
	if task.Priority != models.Low && task.Priority != models.Medium && task.Priority != models.High {
		return errors.New("priority must be low, medium or high")
	}
	if task.Status == "" {
		return errors.New("status is required")
	}
	if task.Status != models.Pending && task.Status != models.InProgress && task.Status != models.Done {
		return errors.New("status must be pending, in_progress or done")
	}
	if task.DueDate.IsZero() {
		return errors.New("due date is required")
	}
	if task.AssignedTo=="" {
		return errors.New("assigned_to is required")  
	}
	
	
	// check duplicate title
	exists, err := s.repo.ExistsByTitle(task.Title)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("task with this title already exists")
	}

	task.CreatedAt = time.Now()
	return s.repo.Create(task)
}



func (s *TaskService) GetAll(page, limit int, priority, sort string, userID string, isAdmin bool) ([]models.Task, int64, error) {

	// Page validation
	if page < 1 {
		page = 1
	}

	// Limit validation
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // prevent heavy load
	}

	// Sort validation
	if sort != "asc" && sort != "desc" {
		sort = "desc"
	}

	// Priority validation
	validPriorities := map[string]bool{
		"low":    true,
		"medium": true,
		"high":   true,
	}

	if priority != "" && !validPriorities[priority] {
		return nil, 0, errors.New("invalid priority value")
	}

	// User validation (IMPORTANT)
	if !isAdmin && userID == "" {
		return nil, 0, errors.New("unauthorized user")
	}

	// Call repository
	return s.repo.GetAll(page, limit, priority, sort, userID, isAdmin)
}

func (s *TaskService) UpdateById(id string, tasks models.Task) error{
	if id == ""{
		return errors.New("Invalid id")
	}
	return s.repo.UpdateByID(id, tasks)
}

func (s *TaskService) GetById(id string) ( models.Task, error){
	if id == ""{
		return models.Task{}, errors.New("Invalid id")
	}
	return s.repo.GetByID(id)
}

func (s *TaskService) Delete(id string) ([]models.Task, error){
	if id == ""{
		return nil, errors.New("Invalid id")
	}
	
	return s.repo.Delete(id)
}