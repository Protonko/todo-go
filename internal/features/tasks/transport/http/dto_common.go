package tasks_transport_http

import (
	"time"

	"github.com/Protonko/todo-go/internal/core/domain"
)

type TaskDTOResponse struct {
	ID           int        `json:"id"`
	Version      int        `json:"version"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	Completed    bool       `json:"completed"`
	CreatedAt    time.Time  `json:"createdAt"`
	CompletedAt  *time.Time `json:"completedAt"`
	AuthorUserID int        `json:"authorUserID"`
}

func taskDTOFromDomain(task domain.Task) TaskDTOResponse {
	return TaskDTOResponse{
		ID:           task.ID,
		Version:      task.Version,
		Title:        task.Title,
		Description:  task.Description,
		Completed:    task.Completed,
		CreatedAt:    task.CreatedAt,
		CompletedAt:  task.CompletedAt,
		AuthorUserID: task.AuthorUserID,
	}
}

func taskDTOFromDomains(tasks []domain.Task) []TaskDTOResponse {
	taskDTOs := make([]TaskDTOResponse, len(tasks))

	for i, task := range tasks {
		taskDTOs[i] = taskDTOFromDomain(task)
	}

	return taskDTOs
}
