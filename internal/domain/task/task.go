package task

import (
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Task — задача в трекере. Может быть одноразовой или периодической.
//
// Поведение по StartDate / EndDate / Recurrence:
//   - Если Recurrence == nil и StartDate == nil — это «бессрочная» задача
//     (как было в исходной реализации). В выдаче occurrences она не появляется.
//   - Если Recurrence == nil и StartDate != nil — это одноразовая задача,
//     которая появится в occurrences ровно один раз — на StartDate.
//   - Если Recurrence != nil — задача периодическая. StartDate обязателен,
//     он задаёт нижнюю границу и фазу для типа daily.
//     EndDate (опционален) ограничивает задачу сверху.
type Task struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      Status      `json:"status"`
	StartDate   *Date       `json:"start_date,omitempty"`
	EndDate     *Date       `json:"end_date,omitempty"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// ErrInvalidSchedule возвращается при недопустимой комбинации
// StartDate/EndDate/Recurrence на уровне Task.
var ErrInvalidSchedule = errors.New("invalid task schedule")

// ValidateSchedule проверяет согласованность полей расписания у задачи.
//
// Правила:
//   - Если Recurrence != nil, то StartDate обязателен.
//   - Если EndDate != nil, то StartDate обязателен и EndDate >= StartDate.
//   - Само Recurrence валидируется отдельно через Recurrence.Validate.
func ValidateSchedule(startDate *Date, endDate *Date, rec *Recurrence) error {
	if rec != nil && startDate == nil {
		return fmt.Errorf("%w: start_date is required for recurring tasks", ErrInvalidSchedule)
	}

	if endDate != nil {
		if startDate == nil {
			return fmt.Errorf("%w: start_date is required when end_date is set", ErrInvalidSchedule)
		}
		if endDate.Before(*startDate) {
			return fmt.Errorf("%w: end_date must be on or after start_date", ErrInvalidSchedule)
		}
	}

	if err := rec.Validate(); err != nil {
		return err
	}

	return nil
}
