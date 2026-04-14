package service

import (
	"errors"

	"github.com/fiwle/todo-api/internal/models"
	"github.com/fiwle/todo-api/internal/repository"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) AddTask(title, description string) (*models.Task, error) {
	if title == "" {
		return nil, errors.New("заголовок не может быть пустым")
	}
	task := &models.Task{
		Title:       title,
		Description: description,
		Done:        false,
	}
	err := s.repo.Create(task)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) ListTasks() ([]models.Task, error) {
	return s.repo.GetAll()
}

func (s *TaskService) UpdateTask(id int64, title, description string, done *bool) error {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if title != "" {
		task.Title = title
	}
	if description != "" {
		task.Description = description
	}
	if done != nil {
		task.Done = *done
	}
	return s.repo.Update(task)
}

func (s *TaskService) DeleteTask(id int64) error {
	return s.repo.Delete(id)
}

func (s *TaskService) GetTaskByID(id int64) (*models.Task, error) {
	return s.repo.GetByID(id)
}
