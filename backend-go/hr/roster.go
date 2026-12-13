package hr

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/model"

	"app/models"
)

const (
	FlagLate      = "late"
	FlagLeftEarly = "left_early"
	FlagOffRoster = "off_roster"
)

// Tolerance is how far from a shift's start or end someone may be before they are flagged late or as
// having left early.
func Tolerance(shift time.Duration) time.Duration {
	// TODO(human): decide the lateness policy. A flat 10 minutes is the default below. You might scale it
	// with the shift (for example a 4-hour part-time shift gets less slack than a 9-hour one), or use a
	// bigger window for leaving early than for arriving late.
	return 10 * time.Minute
}

// Plan is what the published roster says about one employee on one day.
type Plan struct {
	Shifts []models.Shift
	// Published is true when any roster was published for that day, so a missing shift means "off roster"
	// and not "nobody has made a roster yet".
	Published bool
}

// Plans maps "employeeID|date" to the published roster for that day.
type Plans map[string]Plan

func planKey(employeeID int64, workDate string) string {
	return fmt.Sprintf("%d|%s", employeeID, workDate)
}

// Of returns the plan for an employee on a day.
func (p Plans) Of(employeeID int64, workDate string, published map[string]bool) Plan {
	plan := p[planKey(employeeID, workDate)]
	plan.Published = published[workDate]

	return plan
}

// LoadPlans reads the published shifts for the days the entries fall on (in the shop's time zone).
func LoadPlans(ctx context.Context, entries []models.AttendanceEntry, location *time.Location) (Plans, map[string]bool, error) {
	days := map[string]bool{}
	for _, entry := range entries {
		days[day(entry.ClockInAt, location)] = true
	}
	plans, published := Plans{}, map[string]bool{}
	if len(days) == 0 {
		return plans, published, nil
	}

	list := make([]string, 0, len(days))
	for workDate := range days {
		list = append(list, workDate)
	}
	shifts, err := model.Query[models.Shift]().WhereIn("work_date", list).WhereNotNull("published_at").OrderBy("start_time").Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, shift := range shifts {
		published[shift.WorkDate] = true
		key := planKey(shift.EmployeeID, shift.WorkDate)
		plan := plans[key]
		plan.Shifts = append(plan.Shifts, shift)
		plans[key] = plan
	}

	return plans, published, nil
}

// rosterFlags compares an entry with the shift it belongs to: the one starting closest to the clock-in.
func rosterFlags(entry models.AttendanceEntry, plan Plan, location *time.Location) []string {
	if len(plan.Shifts) == 0 {
		if plan.Published {
			return []string{FlagOffRoster}
		}

		return nil
	}

	var start, end time.Time
	var nearest time.Duration
	for index, shift := range plan.Shifts {
		from, to, ok := ShiftTimes(shift, location)
		if !ok {
			continue
		}
		gap := from.Sub(entry.ClockInAt)
		if gap < 0 {
			gap = -gap
		}
		if index == 0 || gap < nearest {
			start, end, nearest = from, to, gap
		}
	}
	if start.IsZero() {
		return nil
	}

	var flags []string
	tolerance := Tolerance(end.Sub(start))
	if entry.ClockInAt.After(start.Add(tolerance)) {
		flags = append(flags, FlagLate)
	}
	if entry.ClockOutAt != nil && entry.ClockOutAt.Before(end.Add(-tolerance)) {
		flags = append(flags, FlagLeftEarly)
	}

	return flags
}

// ShiftTimes turns a shift's text date and times into moments on the shop's clock.
func ShiftTimes(shift models.Shift, location *time.Location) (start, end time.Time, ok bool) {
	start, errStart := time.ParseInLocation("2006-01-02 15:04", shift.WorkDate+" "+shift.StartTime, location)
	end, errEnd := time.ParseInLocation("2006-01-02 15:04", shift.WorkDate+" "+shift.EndTime, location)

	return start, end, errStart == nil && errEnd == nil
}

// PlanFor returns the plan for an entry's employee on the day it started.
func PlanFor(plans Plans, published map[string]bool, entry models.AttendanceEntry, location *time.Location) Plan {
	return plans.Of(entry.EmployeeID, day(entry.ClockInAt, location), published)
}
