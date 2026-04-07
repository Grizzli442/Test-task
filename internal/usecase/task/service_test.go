package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// fakeRepo — простая in-memory реализация Repository для тестов usecase.
type fakeRepo struct {
	tasks  map[int64]*taskdomain.Task
	nextID int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{tasks: map[int64]*taskdomain.Task{}, nextID: 0}
}

func (r *fakeRepo) Create(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	r.nextID++
	t.ID = r.nextID
	cp := *t
	r.tasks[cp.ID] = &cp
	return &cp, nil
}

func (r *fakeRepo) GetByID(_ context.Context, id int64) (*taskdomain.Task, error) {
	t, ok := r.tasks[id]
	if !ok {
		return nil, taskdomain.ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (r *fakeRepo) Update(_ context.Context, t *taskdomain.Task) (*taskdomain.Task, error) {
	if _, ok := r.tasks[t.ID]; !ok {
		return nil, taskdomain.ErrNotFound
	}
	cp := *t
	r.tasks[cp.ID] = &cp
	return &cp, nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.tasks[id]; !ok {
		return taskdomain.ErrNotFound
	}
	delete(r.tasks, id)
	return nil
}

func (r *fakeRepo) List(_ context.Context) ([]taskdomain.Task, error) {
	out := make([]taskdomain.Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		out = append(out, *t)
	}
	return out, nil
}

func (r *fakeRepo) ListSchedulable(_ context.Context, from, to taskdomain.Date) ([]taskdomain.Task, error) {
	out := make([]taskdomain.Task, 0)
	for _, t := range r.tasks {
		if t.StartDate == nil {
			continue
		}
		if t.StartDate.After(to) {
			continue
		}
		if t.EndDate != nil && t.EndDate.Before(from) {
			continue
		}
		out = append(out, *t)
	}
	return out, nil
}

func d(y int, m time.Month, day int) taskdomain.Date {
	return taskdomain.Date{Year: y, Month: m, Day: day}
}

func TestService_Create_Recurring(t *testing.T) {
	svc := NewService(newFakeRepo())
	ctx := context.Background()

	start := d(2026, time.April, 1)
	created, err := svc.Create(ctx, CreateInput{
		Title:      "Daily call",
		StartDate:  &start,
		Recurrence: &taskdomain.Recurrence{Type: taskdomain.RecurrenceDaily, Interval: 1},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected ID assigned")
	}
	if created.Recurrence == nil || created.Recurrence.Type != taskdomain.RecurrenceDaily {
		t.Fatalf("recurrence not preserved: %+v", created.Recurrence)
	}
}

func TestService_Create_RecurringWithoutStart_Fails(t *testing.T) {
	svc := NewService(newFakeRepo())
	_, err := svc.Create(context.Background(), CreateInput{
		Title:      "x",
		Recurrence: &taskdomain.Recurrence{Type: taskdomain.RecurrenceDaily, Interval: 1},
	})
	if err == nil {
		t.Fatal("expected error: recurring without start_date")
	}
}

func TestService_ListOccurrences(t *testing.T) {
	svc := NewService(newFakeRepo())
	ctx := context.Background()

	apr1 := d(2026, time.April, 1)
	apr30 := d(2026, time.April, 30)

	// Daily, every 2 days, starting Apr 1
	_, _ = svc.Create(ctx, CreateInput{
		Title:      "Daily-2",
		StartDate:  &apr1,
		Recurrence: &taskdomain.Recurrence{Type: taskdomain.RecurrenceDaily, Interval: 2},
	})

	// Monthly day 15
	_, _ = svc.Create(ctx, CreateInput{
		Title:      "Inventory",
		StartDate:  &apr1,
		Recurrence: &taskdomain.Recurrence{Type: taskdomain.RecurrenceMonthlyDay, Day: 15},
	})

	// Specific dates
	_, _ = svc.Create(ctx, CreateInput{
		Title:     "Surgery",
		StartDate: &apr1,
		Recurrence: &taskdomain.Recurrence{
			Type:  taskdomain.RecurrenceDates,
			Dates: []taskdomain.Date{d(2026, time.April, 5), d(2026, time.April, 20)},
		},
	})

	// Even days
	_, _ = svc.Create(ctx, CreateInput{
		Title:      "Reports",
		StartDate:  &apr1,
		Recurrence: &taskdomain.Recurrence{Type: taskdomain.RecurrenceEvenDays},
	})

	// One-shot task on Apr 10
	apr10 := d(2026, time.April, 10)
	_, _ = svc.Create(ctx, CreateInput{
		Title:     "One-shot",
		StartDate: &apr10,
	})

	occs, err := svc.ListOccurrences(ctx, apr1, apr30)
	if err != nil {
		t.Fatalf("ListOccurrences: %v", err)
	}

	// Daily-2 starting Apr 1 with interval 2 → 1,3,5,...,29 = 15 occurrences
	// Inventory monthly_day 15 → 15 = 1 occurrence
	// Surgery dates → 5, 20 = 2 occurrences
	// Reports even days → 2,4,6,...,30 = 15 occurrences
	// One-shot → 10 = 1 occurrence
	expected := 15 + 1 + 2 + 15 + 1
	if len(occs) != expected {
		t.Fatalf("expected %d occurrences, got %d", expected, len(occs))
	}

	// Sort check: dates should be non-decreasing
	for i := 1; i < len(occs); i++ {
		if occs[i].Date.Before(occs[i-1].Date) {
			t.Fatalf("not sorted at index %d: %s before %s", i, occs[i].Date, occs[i-1].Date)
		}
	}
}

func TestService_ListOccurrences_WindowTooBig(t *testing.T) {
	svc := NewService(newFakeRepo())
	from := d(2026, time.January, 1)
	to := d(2028, time.January, 1)
	if _, err := svc.ListOccurrences(context.Background(), from, to); err == nil {
		t.Fatal("expected error for too-wide window")
	}
}

func TestService_ListOccurrences_InvalidRange(t *testing.T) {
	svc := NewService(newFakeRepo())
	from := d(2026, time.April, 30)
	to := d(2026, time.April, 1)
	if _, err := svc.ListOccurrences(context.Background(), from, to); err == nil {
		t.Fatal("expected error for inverted range")
	}
}
