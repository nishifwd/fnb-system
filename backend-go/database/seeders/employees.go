package seeders

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/hash"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/booking"
	"app/models"
)

// employees adds a few made-up people for the demo café. IC numbers and bank accounts are fake.
func employees(ctx context.Context) error {
	people := []struct {
		name, position, employment, pay string
		rateCents                       int64
		start                           string
	}{
		{"Aisyah Rahman", "Head Barista", models.EmploymentFullTime, models.PayMonthly, 280000, "2024-03-01"},
		{"Daniel Tan", "Cook", models.EmploymentFullTime, models.PayMonthly, 320000, "2023-08-14"},
		{"Siti Nurhaliza", "Waitress", models.EmploymentPartTime, models.PayHourly, 1000, "2025-06-02"},
		{"Kumar Raj", "Dishwasher", models.EmploymentPartTime, models.PayHourly, 900, "2025-09-15"},
		{"Mei Ling", "Cashier", models.EmploymentContract, models.PayMonthly, 240000, "2026-01-05"},
	}

	pin, err := hash.Make(ctx, "1234")
	if err != nil {
		return err
	}

	for index, person := range people {
		_, _, err := model.FirstOrCreate[models.Employee](ctx,
			db.Values{"name": person.name},
			db.Values{
				"position":        person.position,
				"employment_type": person.employment,
				"pay_basis":       person.pay,
				"rate_cents":      person.rateCents,
				"start_date":      person.start,
				"phone":           "012-000 000" + string(rune('0'+index)),
				"ic_number":       "000000-00-000" + string(rune('0'+index)),
				"bank_name":       "Demo Bank",
				"bank_account":    "000000000" + string(rune('0'+index)),
				"is_active":       true,
				"pin_hash":        pin,
			},
		)
		if err != nil {
			return err
		}
	}

	if err := attendanceDemo(ctx); err != nil {
		return err
	}

	return rosterDemo(ctx)
}

// attendanceDemo adds a few past shifts so the Attendance screen has something to show. Demo PIN for everyone is 1234.
func attendanceDemo(ctx context.Context) error {
	exists, err := model.Query[models.AttendanceEntry]().Exists(ctx)
	if err != nil || exists {
		return err
	}

	staff, err := model.Query[models.Employee]().OrderBy("id").Get(ctx)
	if err != nil || len(staff) < 4 {
		return err
	}

	today := date.StartOfDay(date.Now(ctx))
	at := func(daysAgo int, hour, minute int) time.Time {
		return today.AddDate(0, 0, -daysAgo).Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	}
	correctedAt := at(1, 18, 0)
	reason := "Forgot to clock out, confirmed with the shift lead"
	rows := []models.AttendanceEntry{}
	for days := 1; days <= 2; days++ {
		for i, who := range staff[:3] {
			in, out := at(days, 8, 55+i*5), at(days, 17, 30+i*10)
			rows = append(rows, models.AttendanceEntry{EmployeeID: who.ID, ClockInAt: in, ClockOutAt: &out})
		}
	}
	forgot := at(3, 9, 0)
	rows = append(rows,
		models.AttendanceEntry{EmployeeID: staff[3].ID, ClockInAt: forgot},
		models.AttendanceEntry{
			EmployeeID: staff[4].ID, ClockInAt: at(1, 10, 0), ClockOutAt: ptr(at(1, 19, 0)),
			OriginalClockInAt: ptr(at(1, 10, 30)), OriginalClockOutAt: ptr(at(1, 18, 45)),
			CorrectedAt: &correctedAt, CorrectionReason: &reason,
		},
	)

	for i := range rows {
		if err := model.Create(ctx, &rows[i]); err != nil {
			return err
		}
	}

	return nil
}

func ptr[T any](value T) *T { return &value }

// rosterDemo plans this week (published) and next week (drafts) so the Roster screen and the
// late / left-early flags have something to show.
func rosterDemo(ctx context.Context) error {
	exists, err := model.Query[models.Shift]().Exists(ctx)
	if err != nil || exists {
		return err
	}
	staff, err := model.Query[models.Employee]().OrderBy("id").Get(ctx)
	if err != nil || len(staff) < 5 {
		return err
	}
	location, err := booking.Timezone(ctx)
	if err != nil {
		return err
	}

	// Which weekdays (Monday = 0) each person works, and when.
	plan := []struct {
		days       []int
		start, end string
		note       string
	}{
		{[]int{0, 1, 2, 3, 4}, "08:00", "16:00", "Opening"},
		{[]int{0, 1, 2, 3, 4}, "08:00", "16:00", "Kitchen"},
		{[]int{1, 2, 3, 4, 5}, "12:00", "20:00", ""},
		{[]int{4, 5, 6}, "11:00", "19:00", "Dishes"},
		{[]int{0, 1, 2, 3, 4}, "10:00", "18:00", "Till"},
	}

	today := date.StartOfDay(date.Now(ctx).In(location))
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	published := date.Now(ctx)
	for weekOffset := 0; weekOffset < 2; weekOffset++ {
		for index, row := range plan {
			for _, day := range row.days {
				shift := models.Shift{
					EmployeeID: staff[index].ID,
					WorkDate:   monday.AddDate(0, 0, weekOffset*7+day).Format(time.DateOnly),
					StartTime:  row.start, EndTime: row.end,
				}
				if row.note != "" {
					shift.Note = ptr(row.note)
				}
				if weekOffset == 0 {
					shift.PublishedAt = &published
				}
				if err := model.Create(ctx, &shift); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
