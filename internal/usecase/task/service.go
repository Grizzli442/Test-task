package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// maxOccurrenceWindowDays — максимальная ширина окна для ListOccurrences.
// Защита от случайного запроса на несколько лет, который заставит сервер
// прокручивать миллионы дат.
const maxOccurrenceWindowDays = 366

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		StartDate:   normalized.StartDate,
		EndDate:     normalized.EndDate,
		Recurrence:  normalized.Recurrence,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	return s.repo.Create(ctx, model)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		StartDate:   normalized.StartDate,
		EndDate:     normalized.EndDate,
		Recurrence:  normalized.Recurrence,
		UpdatedAt:   s.now(),
	}

	return s.repo.Update(ctx, model)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// ListOccurrences возвращает развёрнутый календарь задач в диапазоне [from, to].
//
// Алгоритм:
//  1. Загружаем из БД все задачи, у которых start_date пересекается с окном.
//  2. Для каждой даты в окне проверяем все задачи через Recurrence.Occurs.
//  3. Сортируем результат по дате, затем по id для детерминированности.
//
// Сложность — O((to - from) * N), где N — число задач с расписанием.
// Для медицинских трекеров с десятками-сотнями задач этого более чем достаточно.
// При дальнейшем росте можно специализировать обход для каждого типа правил.
func (s *Service) ListOccurrences(ctx context.Context, from, to taskdomain.Date) ([]Occurrence, error) {
	if to.Before(from) {
		return nil, fmt.Errorf("%w: 'to' must be on or after 'from'", ErrInvalidInput)
	}

	// Защита от чрезмерно широкого окна.
	days := int(to.Time().Sub(from.Time()).Hours()/24) + 1
	if days > maxOccurrenceWindowDays {
		return nil, fmt.Errorf("%w: occurrence window must not exceed %d days", ErrInvalidInput, maxOccurrenceWindowDays)
	}

	tasks, err := s.repo.ListSchedulable(ctx, from, to)
	if err != nil {
		return nil, err
	}

	result := make([]Occurrence, 0, len(tasks))

	for _, t := range tasks {
		// эффективное окно для конкретной задачи — пересечение [from..to]
		// с её собственным [start_date..end_date]
		taskStart := from
		if t.StartDate != nil && t.StartDate.After(from) {
			taskStart = *t.StartDate
		}
		taskEnd := to
		if t.EndDate != nil && t.EndDate.Before(to) {
			taskEnd = *t.EndDate
		}
		if taskEnd.Before(taskStart) {
			continue
		}

		// Особый случай: одноразовая задача (Recurrence == nil) — даёт ровно
		// одну точку на StartDate, если она попадает в окно.
		if t.Recurrence == nil {
			if t.StartDate != nil && !t.StartDate.Before(from) && !t.StartDate.After(to) {
				result = append(result, Occurrence{
					TaskID:      t.ID,
					Date:        *t.StartDate,
					Title:       t.Title,
					Description: t.Description,
					Status:      t.Status,
				})
			}
			continue
		}

		for cur := taskStart; !cur.After(taskEnd); cur = cur.AddDays(1) {
			if t.Recurrence.Occurs(cur, *t.StartDate, t.EndDate) {
				result = append(result, Occurrence{
					TaskID:      t.ID,
					Date:        cur,
					Title:       t.Title,
					Description: t.Description,
					Status:      t.Status,
				})
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Date.Equal(result[j].Date) {
			return result[i].TaskID < result[j].TaskID
		}
		return result[i].Date.Before(result[j].Date)
	})

	return result, nil
}

// validateCreateInput нормализует и валидирует входные данные на создание.
func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := taskdomain.ValidateSchedule(input.StartDate, input.EndDate, input.Recurrence); err != nil {
		return CreateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	return input, nil
}

// validateUpdateInput нормализует и валидирует входные данные на обновление.
func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := taskdomain.ValidateSchedule(input.StartDate, input.EndDate, input.Recurrence); err != nil {
		return UpdateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	return input, nil
}
