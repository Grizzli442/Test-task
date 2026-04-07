package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, start_date, end_date, recurrence, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, status, start_date, end_date, recurrence, created_at, updated_at
	`

	startDate := dateToTime(t.StartDate)
	endDate := dateToTime(t.EndDate)
	recJSON, err := marshalRecurrence(t.Recurrence)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(ctx, query,
		t.Title, t.Description, t.Status, startDate, endDate, recJSON, t.CreatedAt, t.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, start_date, end_date, recurrence, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

func (r *Repository) Update(ctx context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title       = $1,
		    description = $2,
		    status      = $3,
		    start_date  = $4,
		    end_date    = $5,
		    recurrence  = $6,
		    updated_at  = $7
		WHERE id = $8
		RETURNING id, title, description, status, start_date, end_date, recurrence, created_at, updated_at
	`

	startDate := dateToTime(t.StartDate)
	endDate := dateToTime(t.EndDate)
	recJSON, err := marshalRecurrence(t.Recurrence)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(ctx, query,
		t.Title, t.Description, t.Status, startDate, endDate, recJSON, t.UpdatedAt, t.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, start_date, end_date, recurrence, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListSchedulable возвращает все задачи, у которых есть start_date —
// то есть кандидатов на материализацию в occurrences.
//
// Дополнительно фильтруем по верхней границе by `start_date <= to`,
// чтобы не таскать из БД задачи, начало которых заведомо позже окна.
// Нижняя граница (end_date >= from) тоже учитывается, если end_date задан.
func (r *Repository) ListSchedulable(ctx context.Context, from, to taskdomain.Date) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, start_date, end_date, recurrence, created_at, updated_at
		FROM tasks
		WHERE start_date IS NOT NULL
		  AND start_date <= $2
		  AND (end_date IS NULL OR end_date >= $1)
		ORDER BY id ASC
	`

	rows, err := r.pool.Query(ctx, query, from.Time(), to.Time())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		t          taskdomain.Task
		status     string
		startDate  *time.Time
		endDate    *time.Time
		recJSONRaw []byte
	)

	if err := scanner.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&status,
		&startDate,
		&endDate,
		&recJSONRaw,
		&t.CreatedAt,
		&t.UpdatedAt,
	); err != nil {
		return nil, err
	}

	t.Status = taskdomain.Status(status)
	if startDate != nil {
		d := taskdomain.NewDate(*startDate)
		t.StartDate = &d
	}
	if endDate != nil {
		d := taskdomain.NewDate(*endDate)
		t.EndDate = &d
	}
	if len(recJSONRaw) > 0 {
		var rec taskdomain.Recurrence
		if err := json.Unmarshal(recJSONRaw, &rec); err != nil {
			return nil, err
		}
		t.Recurrence = &rec
	}

	return &t, nil
}

// dateToTime превращает *Date в *time.Time для драйвера pgx.
// nil остаётся nil — pgx запишет это как NULL.
func dateToTime(d *taskdomain.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := d.Time()
	return &t
}

// marshalRecurrence сериализует Recurrence в JSON для столбца JSONB.
// nil превращается в nil — pgx запишет это как NULL.
func marshalRecurrence(r *taskdomain.Recurrence) ([]byte, error) {
	if r == nil {
		return nil, nil
	}
	return json.Marshal(r)
}
