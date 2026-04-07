package task

import (
	"errors"
	"fmt"
	"time"
)

// RecurrenceType описывает тип периодичности задачи.
type RecurrenceType string

const (
	// RecurrenceDaily — задача повторяется каждый n-й день, считая от StartDate.
	RecurrenceDaily RecurrenceType = "daily"
	// RecurrenceMonthlyDay — задача создаётся на конкретное число месяца (1..30).
	RecurrenceMonthlyDay RecurrenceType = "monthly_day"
	// RecurrenceDates — задача создаётся только на явно перечисленные даты.
	RecurrenceDates RecurrenceType = "dates"
	// RecurrenceEvenDays — задача создаётся только на чётные числа месяца.
	RecurrenceEvenDays RecurrenceType = "even_days"
	// RecurrenceOddDays — задача создаётся только на нечётные числа месяца.
	RecurrenceOddDays RecurrenceType = "odd_days"
)

// Recurrence — правило повторения задачи.
//
// Правило хранится в виде discriminated union: поле Type определяет,
// какие из дополнительных полей применяются. Невалидные комбинации
// отсекаются методом Validate.
type Recurrence struct {
	Type     RecurrenceType `json:"type"`
	Interval int            `json:"interval,omitempty"` // для daily: каждый n-й день
	Day      int            `json:"day,omitempty"`      // для monthly_day: число месяца 1..30
	Dates    []Date         `json:"dates,omitempty"`    // для dates: список дат
}

// Date — обёртка над time.Time, сериализуется как "YYYY-MM-DD"
// и не зависит от часового пояса.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// NewDate создаёт Date из time.Time, отбрасывая время и таймзону.
func NewDate(t time.Time) Date {
	t = t.UTC()
	return Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}

// ParseDate парсит дату в формате "YYYY-MM-DD".
func ParseDate(s string) (Date, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return Date{}, fmt.Errorf("invalid date %q: expected YYYY-MM-DD", s)
	}
	return NewDate(t), nil
}

// Time возвращает дату как time.Time на 00:00 UTC.
func (d Date) Time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}

// String возвращает дату в формате "YYYY-MM-DD".
func (d Date) String() string {
	return d.Time().Format("2006-01-02")
}

// Equal сравнивает две даты по году, месяцу и дню.
func (d Date) Equal(other Date) bool {
	return d.Year == other.Year && d.Month == other.Month && d.Day == other.Day
}

// Before возвращает true, если d строго раньше other.
func (d Date) Before(other Date) bool {
	return d.Time().Before(other.Time())
}

// After возвращает true, если d строго позже other.
func (d Date) After(other Date) bool {
	return d.Time().After(other.Time())
}

// AddDays возвращает новую дату со сдвигом на n дней.
func (d Date) AddDays(n int) Date {
	return NewDate(d.Time().AddDate(0, 0, n))
}

// MarshalJSON сериализует Date в "YYYY-MM-DD".
func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.String() + `"`), nil
}

// UnmarshalJSON парсит дату из строки "YYYY-MM-DD".
func (d *Date) UnmarshalJSON(b []byte) error {
	if len(b) < 2 || b[0] != '"' || b[len(b)-1] != '"' {
		return errors.New("date must be a JSON string in YYYY-MM-DD format")
	}
	parsed, err := ParseDate(string(b[1 : len(b)-1]))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// ErrInvalidRecurrence возвращается при невалидном правиле повторения.
var ErrInvalidRecurrence = errors.New("invalid recurrence")

// Validate проверяет согласованность полей Recurrence.
//
// Для типов, требующих StartDate (daily), эта функция не проверяет
// его наличие — это делается на уровне Task.Validate, поскольку
// StartDate относится к самой задаче, а не к правилу.
func (r *Recurrence) Validate() error {
	if r == nil {
		return nil
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.Interval < 1 {
			return fmt.Errorf("%w: daily.interval must be >= 1", ErrInvalidRecurrence)
		}
		if r.Day != 0 || len(r.Dates) > 0 {
			return fmt.Errorf("%w: daily must not contain day or dates", ErrInvalidRecurrence)
		}

	case RecurrenceMonthlyDay:
		if r.Day < 1 || r.Day > 30 {
			return fmt.Errorf("%w: monthly_day.day must be in 1..30", ErrInvalidRecurrence)
		}
		if r.Interval != 0 || len(r.Dates) > 0 {
			return fmt.Errorf("%w: monthly_day must not contain interval or dates", ErrInvalidRecurrence)
		}

	case RecurrenceDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("%w: dates must not be empty", ErrInvalidRecurrence)
		}
		seen := make(map[Date]struct{}, len(r.Dates))
		for _, d := range r.Dates {
			if _, dup := seen[d]; dup {
				return fmt.Errorf("%w: dates must be unique (%s)", ErrInvalidRecurrence, d)
			}
			seen[d] = struct{}{}
		}
		if r.Interval != 0 || r.Day != 0 {
			return fmt.Errorf("%w: dates must not contain interval or day", ErrInvalidRecurrence)
		}

	case RecurrenceEvenDays, RecurrenceOddDays:
		if r.Interval != 0 || r.Day != 0 || len(r.Dates) > 0 {
			return fmt.Errorf("%w: %s must not contain extra fields", ErrInvalidRecurrence, r.Type)
		}

	default:
		return fmt.Errorf("%w: unknown type %q", ErrInvalidRecurrence, r.Type)
	}

	return nil
}

// Occurs возвращает true, если задача с данным правилом и StartDate
// должна быть создана на указанную дату.
//
// startDate — обязательная якорная дата (для daily она задаёт фазу,
// для остальных типов — нижнюю границу).
// endDate — опциональная верхняя граница (если не nil).
func (r *Recurrence) Occurs(date Date, startDate Date, endDate *Date) bool {
	if r == nil {
		// одноразовая задача — попадает только ровно на startDate
		return date.Equal(startDate)
	}

	if date.Before(startDate) {
		return false
	}
	if endDate != nil && date.After(*endDate) {
		return false
	}

	switch r.Type {
	case RecurrenceDaily:
		days := int(date.Time().Sub(startDate.Time()).Hours() / 24)
		return days%r.Interval == 0

	case RecurrenceMonthlyDay:
		return date.Day == r.Day

	case RecurrenceDates:
		for _, d := range r.Dates {
			if d.Equal(date) {
				return true
			}
		}
		return false

	case RecurrenceEvenDays:
		return date.Day%2 == 0

	case RecurrenceOddDays:
		return date.Day%2 == 1
	}

	return false
}
