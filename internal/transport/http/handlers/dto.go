package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// taskMutationDTO — JSON-тело запроса для POST/PUT задач.
//
// Поля StartDate, EndDate, Recurrence — опциональны.
// Если задано Recurrence, StartDate обязателен (валидируется в usecase/domain).
type taskMutationDTO struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      taskdomain.Status      `json:"status"`
	StartDate   *taskdomain.Date       `json:"start_date,omitempty"`
	EndDate     *taskdomain.Date       `json:"end_date,omitempty"`
	Recurrence  *taskdomain.Recurrence `json:"recurrence,omitempty"`
}

// taskDTO — представление задачи в ответе API.
type taskDTO struct {
	ID          int64                  `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      taskdomain.Status      `json:"status"`
	StartDate   *taskdomain.Date       `json:"start_date,omitempty"`
	EndDate     *taskdomain.Date       `json:"end_date,omitempty"`
	Recurrence  *taskdomain.Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		StartDate:   task.StartDate,
		EndDate:     task.EndDate,
		Recurrence:  task.Recurrence,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// occurrenceDTO — конкретное вхождение задачи в календарь.
type occurrenceDTO struct {
	TaskID      int64             `json:"task_id"`
	Date        taskdomain.Date   `json:"date"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}
