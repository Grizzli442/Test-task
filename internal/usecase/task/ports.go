package task

import (
	"context"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	ListSchedulable(ctx context.Context, from, to taskdomain.Date) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
	ListOccurrences(ctx context.Context, from, to taskdomain.Date) ([]Occurrence, error)
}

// CreateInput — параметры для создания задачи. Поля расписания опциональны.
type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	StartDate   *taskdomain.Date
	EndDate     *taskdomain.Date
	Recurrence  *taskdomain.Recurrence
}

// UpdateInput — параметры для обновления задачи. Поля расписания опциональны.
type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	StartDate   *taskdomain.Date
	EndDate     *taskdomain.Date
	Recurrence  *taskdomain.Recurrence
}

// Occurrence — конкретное вхождение задачи в календарь на определённую дату.
//
// Это вычисленное представление: один Task может породить много Occurrence.
// Хранение в БД отсутствует — занимаемся материализацией только на запрос.
type Occurrence struct {
	TaskID      int64
	Date        taskdomain.Date
	Title       string
	Description string
	Status      taskdomain.Status
}
