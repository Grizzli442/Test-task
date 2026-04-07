package task

import (
	"errors"
	"testing"
	"time"
)

func d(y int, m time.Month, day int) Date {
	return Date{Year: y, Month: m, Day: day}
}

func ptrDate(x Date) *Date { return &x }

func TestRecurrenceValidate(t *testing.T) {
	tests := []struct {
		name    string
		rec     *Recurrence
		wantErr bool
	}{
		{"nil is valid", nil, false},
		{"daily ok", &Recurrence{Type: RecurrenceDaily, Interval: 2}, false},
		{"daily zero interval", &Recurrence{Type: RecurrenceDaily, Interval: 0}, true},
		{"daily negative interval", &Recurrence{Type: RecurrenceDaily, Interval: -1}, true},
		{"daily with day", &Recurrence{Type: RecurrenceDaily, Interval: 1, Day: 5}, true},
		{"monthly ok", &Recurrence{Type: RecurrenceMonthlyDay, Day: 15}, false},
		{"monthly day 0", &Recurrence{Type: RecurrenceMonthlyDay, Day: 0}, true},
		{"monthly day 31", &Recurrence{Type: RecurrenceMonthlyDay, Day: 31}, true},
		{"monthly with interval", &Recurrence{Type: RecurrenceMonthlyDay, Day: 5, Interval: 2}, true},
		{"dates ok", &Recurrence{Type: RecurrenceDates, Dates: []Date{d(2026, time.April, 1), d(2026, time.April, 15)}}, false},
		{"dates empty", &Recurrence{Type: RecurrenceDates}, true},
		{"dates duplicates", &Recurrence{Type: RecurrenceDates, Dates: []Date{d(2026, time.April, 1), d(2026, time.April, 1)}}, true},
		{"even days ok", &Recurrence{Type: RecurrenceEvenDays}, false},
		{"odd days ok", &Recurrence{Type: RecurrenceOddDays}, false},
		{"even days with day", &Recurrence{Type: RecurrenceEvenDays, Day: 2}, true},
		{"unknown type", &Recurrence{Type: "weekly"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rec.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr && err != nil && !errors.Is(err, ErrInvalidRecurrence) {
				t.Fatalf("expected ErrInvalidRecurrence, got %v", err)
			}
		})
	}
}

func TestRecurrenceOccurs(t *testing.T) {
	tests := []struct {
		name      string
		rec       *Recurrence
		startDate Date
		endDate   *Date
		date      Date
		want      bool
	}{
		// nil recurrence — одноразовая задача
		{"nil match", nil, d(2026, time.April, 10), nil, d(2026, time.April, 10), true},
		{"nil no match", nil, d(2026, time.April, 10), nil, d(2026, time.April, 11), false},

		// daily
		{"daily every day match", &Recurrence{Type: RecurrenceDaily, Interval: 1}, d(2026, time.April, 1), nil, d(2026, time.April, 5), true},
		{"daily every 2nd, even", &Recurrence{Type: RecurrenceDaily, Interval: 2}, d(2026, time.April, 1), nil, d(2026, time.April, 3), true},
		{"daily every 2nd, odd offset", &Recurrence{Type: RecurrenceDaily, Interval: 2}, d(2026, time.April, 1), nil, d(2026, time.April, 4), false},
		{"daily every 3rd, hit", &Recurrence{Type: RecurrenceDaily, Interval: 3}, d(2026, time.April, 1), nil, d(2026, time.April, 7), true},
		{"daily before start", &Recurrence{Type: RecurrenceDaily, Interval: 1}, d(2026, time.April, 5), nil, d(2026, time.April, 1), false},
		{"daily after end", &Recurrence{Type: RecurrenceDaily, Interval: 1}, d(2026, time.April, 1), ptrDate(d(2026, time.April, 10)), d(2026, time.April, 11), false},

		// monthly_day
		{"monthly day 15 hit", &Recurrence{Type: RecurrenceMonthlyDay, Day: 15}, d(2026, time.January, 1), nil, d(2026, time.May, 15), true},
		{"monthly day 15 miss", &Recurrence{Type: RecurrenceMonthlyDay, Day: 15}, d(2026, time.January, 1), nil, d(2026, time.May, 14), false},

		// dates
		{"dates hit", &Recurrence{Type: RecurrenceDates, Dates: []Date{d(2026, time.April, 5), d(2026, time.April, 20)}}, d(2026, time.January, 1), nil, d(2026, time.April, 5), true},
		{"dates miss", &Recurrence{Type: RecurrenceDates, Dates: []Date{d(2026, time.April, 5), d(2026, time.April, 20)}}, d(2026, time.January, 1), nil, d(2026, time.April, 6), false},

		// even/odd
		{"even hit", &Recurrence{Type: RecurrenceEvenDays}, d(2026, time.January, 1), nil, d(2026, time.April, 12), true},
		{"even miss", &Recurrence{Type: RecurrenceEvenDays}, d(2026, time.January, 1), nil, d(2026, time.April, 13), false},
		{"odd hit", &Recurrence{Type: RecurrenceOddDays}, d(2026, time.January, 1), nil, d(2026, time.April, 13), true},
		{"odd miss", &Recurrence{Type: RecurrenceOddDays}, d(2026, time.January, 1), nil, d(2026, time.April, 12), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rec.Occurs(tt.date, tt.startDate, tt.endDate)
			if got != tt.want {
				t.Fatalf("Occurs(%s) = %v, want %v", tt.date, got, tt.want)
			}
		})
	}
}

func TestDateMarshalRoundtrip(t *testing.T) {
	x := Date{Year: 2026, Month: time.April, Day: 7}
	got := x.String()
	if got != "2026-04-07" {
		t.Fatalf("String = %q, want 2026-04-07", got)
	}

	parsed, err := ParseDate(got)
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	if !parsed.Equal(x) {
		t.Fatalf("roundtrip mismatch: %v vs %v", parsed, x)
	}
}
