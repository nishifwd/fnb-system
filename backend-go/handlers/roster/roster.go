// Package roster plans who works when. Shifts start as drafts; publishing a week makes them visible to staff.
package roster

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/hr"
	"app/models"
	"app/support"
)

const clock = `^([01]\d|2[0-3]):[0-5]\d$`

type Person struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Position *string `json:"position"`
}

// weekOf returns the Monday of the week holding the requested day, or the current week when none is given.
func weekOf(r *web.Request, requested string) (time.Time, *web.Response) {
	location, err := booking.Timezone(r)
	if err != nil {
		return time.Time{}, web.Fail(err)
	}
	day := date.StartOfDay(date.Now(r).In(location))
	if requested = strings.TrimSpace(requested); requested != "" {
		day, err = time.ParseInLocation(time.DateOnly, requested, location)
		if err != nil || day.Format(time.DateOnly) != requested {
			return time.Time{}, web.Invalid("week", "The week field must match the format Y-m-d.")
		}
	}

	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7)), nil
}

func weekDates(monday time.Time) []string {
	dates := make([]string, 7)
	for index := range dates {
		dates[index] = monday.AddDate(0, 0, index).Format(time.DateOnly)
	}

	return dates
}

func weekShifts(r *web.Request, monday time.Time) ([]models.Shift, error) {
	return model.Query[models.Shift]().WhereIn("work_date", weekDates(monday)).OrderBy("work_date").OrderBy("start_time").Get(r)
}

// Index returns the week's planning grid: active employees and every shift of the week.
func Index(r *web.Request) *web.Response {
	monday, failed := weekOf(r, r.URL.Query().Get("week"))
	if failed != nil {
		return failed
	}

	employees, err := model.Query[models.Employee]().WhereEq("is_active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	shifts, err := weekShifts(r, monday)
	if err != nil {
		return web.Fail(err)
	}

	people := make([]Person, 0, len(employees))
	for _, employee := range employees {
		people = append(people, Person{ID: employee.ID, Name: employee.Name, Position: employee.Position})
	}
	drafts := 0
	for _, shift := range shifts {
		if shift.PublishedAt == nil {
			drafts++
		}
	}
	if shifts == nil {
		shifts = []models.Shift{}
	}

	leaveDays, err := weekLeave(r, monday)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]any{
		"week_start": monday.Format(time.DateOnly),
		"dates":      weekDates(monday),
		"employees":  people,
		"shifts":     shifts,
		"drafts":     drafts,
		"leave":      leaveDays,
	})
}

// OnLeave is approved leave that touches the week, shown on the grid so nobody plans a shift over it.
type OnLeave struct {
	EmployeeID int64  `json:"employee_id"`
	StartDate  string `json:"start_date"`
	EndDate    string `json:"end_date"`
	LeaveType  string `json:"leave_type"`
}

func weekLeave(r *web.Request, monday time.Time) ([]OnLeave, error) {
	requests, err := model.Query[models.LeaveRequest]().WhereEq("status", models.LeaveApproved).
		WhereLe("start_date", monday.AddDate(0, 0, 6).Format(time.DateOnly)).WhereGe("end_date", monday.Format(time.DateOnly)).Get(r)
	if err != nil {
		return nil, err
	}
	types, err := model.Query[models.LeaveType]().Get(r)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, leaveType := range types {
		names[leaveType.ID] = leaveType.Name
	}

	out := make([]OnLeave, 0, len(requests))
	for _, request := range requests {
		out = append(out, OnLeave{EmployeeID: request.EmployeeID, StartDate: request.StartDate, EndDate: request.EndDate, LeaveType: names[request.LeaveTypeID]})
	}

	return out, nil
}

type ShiftForm struct {
	EmployeeID int64   `json:"employee_id"`
	WorkDate   string  `json:"work_date"`
	StartTime  string  `json:"start_time"`
	EndTime    string  `json:"end_time"`
	Note       *string `json:"note"`
}

func (f *ShiftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmployeeID, rule.Required),
		rule.Field(&f.WorkDate, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.StartTime, rule.Required, rule.Regex(clock)),
		rule.Field(&f.EndTime, rule.Required, rule.Regex(clock)),
		rule.Field(&f.Note, rule.Max(200)),
	)
}

// check enforces the rules that need the database: the person works here, the shift ends after it starts
// (no overnight shifts for now), and it does not overlap another of theirs that day.
func (f *ShiftForm) check(r *web.Request, self int64) *web.Response {
	employee, err := model.Find[models.Employee](r, f.EmployeeID)
	if err != nil || !employee.IsActive {
		return web.Invalid("employee_id", "Choose an employee who is currently working here.")
	}
	if f.EndTime <= f.StartTime {
		return web.Invalid("end_time", "The shift must end after it starts. Overnight shifts are not supported yet.")
	}

	others, err := model.Query[models.Shift]().WhereEq("employee_id", f.EmployeeID).WhereEq("work_date", f.WorkDate).WhereNe("id", self).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, other := range others {
		if f.StartTime < other.EndTime && other.StartTime < f.EndTime {
			return web.Invalid("start_time", employee.Name+" already works "+other.StartTime+" to "+other.EndTime+" that day.")
		}
	}

	return nil
}

func clean(note *string) *string {
	if note == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ShiftForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := form.check(r, 0); invalid != nil {
		return invalid
	}

	shift := models.Shift{EmployeeID: form.EmployeeID, WorkDate: form.WorkDate, StartTime: form.StartTime, EndTime: form.EndTime, Note: clean(form.Note)}
	if err := model.Create(r, &shift); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(shift)
}

// Update changes a shift. A published shift stays published, so the change is live for staff straight away.
func Update(r *web.Request) *web.Response {
	shift, err := model.FromRoute[models.Shift](r, "shift")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ShiftForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := form.check(r, shift.ID); invalid != nil {
		return invalid
	}

	err = model.Update(r, &shift, db.Values{
		"employee_id": form.EmployeeID, "work_date": form.WorkDate,
		"start_time": form.StartTime, "end_time": form.EndTime, "note": clean(form.Note),
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(shift)
}

func Destroy(r *web.Request) *web.Response {
	shift, err := model.FromRoute[models.Shift](r, "shift")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &shift); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type WeekForm struct {
	Week string `json:"week"`
}

func (f *WeekForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Week, rule.Required, rule.DateFormat(time.DateOnly)))
}

// Publish makes every draft shift of the week visible to staff.
func Publish(r *web.Request) *web.Response {
	form, err := r.Validate[WeekForm]()
	if err != nil {
		return web.Fail(err)
	}
	monday, failed := weekOf(r, form.Week)
	if failed != nil {
		return failed
	}

	published, err := model.Query[models.Shift]().WhereIn("work_date", weekDates(monday)).WhereNull("published_at").
		Update(r, db.Values{"published_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if published > 0 {
		if err := hr.Audit(r, nil, "roster_published", nil); err != nil {
			return web.Fail(err)
		}
	}

	return support.Data(map[string]any{"published": published})
}

type CopyForm struct {
	From string `json:"from_week"`
	To   string `json:"to_week"`
}

func (f *CopyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.To, rule.Required, rule.DateFormat(time.DateOnly)),
	)
}

// Copy repeats one week's shifts in another as drafts. People who are no longer active are skipped, and so is
// anything that would overlap a shift already planned in the target week.
func Copy(r *web.Request) *web.Response {
	form, err := r.Validate[CopyForm]()
	if err != nil {
		return web.Fail(err)
	}
	from, failed := weekOf(r, form.From)
	if failed != nil {
		return failed
	}
	to, failed := weekOf(r, form.To)
	if failed != nil {
		return failed
	}
	if from.Equal(to) {
		return web.Invalid("to_week", "Choose a different week to copy into.")
	}

	source, err := weekShifts(r, from)
	if err != nil {
		return web.Fail(err)
	}
	existing, err := weekShifts(r, to)
	if err != nil {
		return web.Fail(err)
	}
	active, err := model.Query[models.Employee]().WhereEq("is_active", true).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	working := map[int64]bool{}
	for _, employee := range active {
		working[employee.ID] = true
	}

	offset := int(to.Sub(from).Hours()/24 + 0.5)
	created, skipped := 0, 0
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, shift := range source {
			day, err := time.Parse(time.DateOnly, shift.WorkDate)
			if err != nil || !working[shift.EmployeeID] {
				skipped++
				continue
			}
			target := day.AddDate(0, 0, offset).Format(time.DateOnly)

			clash := false
			for _, other := range existing {
				if other.EmployeeID == shift.EmployeeID && other.WorkDate == target && shift.StartTime < other.EndTime && other.StartTime < shift.EndTime {
					clash = true
					break
				}
			}
			if clash {
				skipped++
				continue
			}

			copied := models.Shift{EmployeeID: shift.EmployeeID, WorkDate: target, StartTime: shift.StartTime, EndTime: shift.EndTime, Note: shift.Note}
			if err := model.Create(ctx, &copied); err != nil {
				return err
			}
			existing = append(existing, copied)
			created++
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]any{"created": created, "skipped": skipped})
}
