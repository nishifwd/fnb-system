package attendance

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/handlers/business/files"
	"app/hr"
	"app/models"
	"app/support"
)

type Entry struct {
	ID                 int64      `json:"id"`
	EmployeeID         int64      `json:"employee_id"`
	EmployeeName       string     `json:"employee_name"`
	ClockInAt          time.Time  `json:"clock_in_at"`
	ClockOutAt         *time.Time `json:"clock_out_at"`
	Minutes            int64      `json:"minutes"`
	Flags              []string   `json:"flags"`
	HasInPhoto         bool       `json:"has_in_photo"`
	HasOutPhoto        bool       `json:"has_out_photo"`
	OriginalClockInAt  *time.Time `json:"original_clock_in_at"`
	OriginalClockOutAt *time.Time `json:"original_clock_out_at"`
	CorrectionReason   *string    `json:"correction_reason"`
	CorrectedAt        *time.Time `json:"corrected_at"`
}

func present(entry models.AttendanceEntry, name string, now time.Time, location *time.Location, plan hr.Plan) Entry {
	end := now
	if entry.ClockOutAt != nil {
		end = *entry.ClockOutAt
	}

	return Entry{
		ID: entry.ID, EmployeeID: entry.EmployeeID, EmployeeName: name,
		ClockInAt: entry.ClockInAt, ClockOutAt: entry.ClockOutAt,
		Minutes:    int64(end.Sub(entry.ClockInAt).Minutes()),
		Flags:      hr.Flags(entry, now, location, plan),
		HasInPhoto: entry.ClockInPhotoPath != nil, HasOutPhoto: entry.ClockOutPhotoPath != nil,
		OriginalClockInAt: entry.OriginalClockInAt, OriginalClockOutAt: entry.OriginalClockOutAt,
		CorrectionReason: entry.CorrectionReason, CorrectedAt: entry.CorrectedAt,
	}
}

// presentOne shows a single entry, loading the roster for its day.
func presentOne(r *web.Request, entry models.AttendanceEntry, name string, now time.Time, location *time.Location) (Entry, error) {
	plans, published, err := hr.LoadPlans(r, []models.AttendanceEntry{entry}, location)
	if err != nil {
		return Entry{}, err
	}

	return present(entry, name, now, location, hr.PlanFor(plans, published, entry, location)), nil
}

func names(r *web.Request) (map[int64]string, error) {
	employees, err := model.Query[models.Employee]().Get(r)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(employees))
	for _, employee := range employees {
		out[employee.ID] = employee.Name
	}

	return out, nil
}

// Index lists one day's entries (in the business time zone), plus anyone still clocked in from an earlier day.
func Index(r *web.Request) *web.Response {
	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	day := date.StartOfDay(now.In(location))
	if requested := strings.TrimSpace(r.URL.Query().Get("date")); requested != "" {
		day, err = time.ParseInLocation(time.DateOnly, requested, location)
		if err != nil || day.Format(time.DateOnly) != requested {
			return web.Invalid("date", "The date field must match the format Y-m-d.")
		}
	}

	entries, err := model.Query[models.AttendanceEntry]().
		WhereGroup(func(q *model.Builder[models.AttendanceEntry]) *model.Builder[models.AttendanceEntry] {
			return q.WhereGe("clock_in_at", day.UTC()).WhereLt("clock_in_at", day.AddDate(0, 0, 1).UTC())
		}).
		OrWhereGroup(func(q *model.Builder[models.AttendanceEntry]) *model.Builder[models.AttendanceEntry] {
			return q.WhereNull("clock_out_at")
		}).
		OrderByDesc("clock_in_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byID, err := names(r)
	if err != nil {
		return web.Fail(err)
	}

	plans, published, err := hr.LoadPlans(r, entries, location)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		resources = append(resources, present(entry, byID[entry.EmployeeID], now, location, hr.PlanFor(plans, published, entry, location)))
	}

	return support.Data(map[string]any{"date": day.Format(time.DateOnly), "entries": resources})
}

// Photo serves one selfie to a manager. Each open is written to the audit log.
func Photo(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.AttendanceEntry](r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	path := entry.ClockInPhotoPath
	switch r.PathValue("kind") {
	case "in":
	case "out":
		path = entry.ClockOutPhotoPath
	default:
		return web.Abort(404)
	}
	if path == nil {
		return web.Abort(404)
	}

	if err := hr.Audit(r, &entry.EmployeeID, "viewed_photo", nil); err != nil {
		return web.Fail(err)
	}

	return files.Serve(path)
}

type EntryForm struct {
	EmployeeID int64      `json:"employee_id"`
	ClockInAt  time.Time  `json:"clock_in_at"`
	ClockOutAt *time.Time `json:"clock_out_at"`
	Reason     string     `json:"reason"`
}

func (f *EntryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClockInAt, rule.Required),
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func (f *EntryForm) check(r *web.Request) *web.Response {
	now := date.Now(r).Add(time.Minute)
	if f.ClockInAt.After(now) {
		return web.Invalid("clock_in_at", "The clock-in time cannot be in the future.")
	}
	if f.ClockOutAt != nil {
		if !f.ClockOutAt.After(f.ClockInAt) {
			return web.Invalid("clock_out_at", "The clock-out time must be after the clock-in time.")
		}
		if f.ClockOutAt.After(now) {
			return web.Invalid("clock_out_at", "The clock-out time cannot be in the future.")
		}
	}

	return nil
}

func openElsewhere(r *web.Request, employeeID, self int64) (bool, error) {
	return model.Query[models.AttendanceEntry]().WhereEq("employee_id", employeeID).WhereNull("clock_out_at").WhereNe("id", self).Exists(r)
}

// Store adds a missed shift by hand. The reason is required and the entry is marked as corrected.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := form.check(r); invalid != nil {
		return invalid
	}

	employee, err := model.Find[models.Employee](r, form.EmployeeID)
	if err != nil {
		return web.Invalid("employee_id", "That employee does not exist.")
	}
	if form.ClockOutAt == nil {
		if open, err := openElsewhere(r, employee.ID, 0); err != nil {
			return web.Fail(err)
		} else if open {
			return web.JSON(map[string]string{"message": employee.Name + " is still clocked in. Close that entry first."}).WithStatus(409)
		}
	}

	now := date.Now(r)
	actor := models.CurrentUser(r)
	reason := strings.TrimSpace(form.Reason)
	entry := models.AttendanceEntry{
		EmployeeID: employee.ID, ClockInAt: form.ClockInAt, ClockOutAt: form.ClockOutAt,
		CorrectedBy: &actor.ID, CorrectedAt: &now, CorrectionReason: &reason,
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}
	if err := hr.Audit(r, &employee.ID, "attendance_added", []string{"clock_in_at", "clock_out_at"}); err != nil {
		return web.Fail(err)
	}

	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := presentOne(r, entry, employee.Name, now, location)
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(view)
}

// Update corrects the times of an entry. The first recorded times are kept in the original_* fields.
func Update(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.AttendanceEntry](r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := form.check(r); invalid != nil {
		return invalid
	}

	employee, err := model.Find[models.Employee](r, entry.EmployeeID)
	if err != nil {
		return web.Fail(err)
	}
	if form.ClockOutAt == nil {
		if open, err := openElsewhere(r, entry.EmployeeID, entry.ID); err != nil {
			return web.Fail(err)
		} else if open {
			return web.JSON(map[string]string{"message": employee.Name + " is still clocked in on another entry."}).WithStatus(409)
		}
	}

	now := date.Now(r)
	actor := models.CurrentUser(r)
	reason := strings.TrimSpace(form.Reason)
	values := db.Values{
		"clock_in_at": form.ClockInAt, "clock_out_at": form.ClockOutAt,
		"corrected_by": actor.ID, "corrected_at": now, "correction_reason": reason,
	}
	if entry.CorrectedAt == nil {
		values["original_clock_in_at"] = entry.ClockInAt
		values["original_clock_out_at"] = entry.ClockOutAt
	}
	if err := model.Update(r, &entry, values); err != nil {
		return web.Fail(err)
	}
	if err := hr.Audit(r, &entry.EmployeeID, "attendance_corrected", []string{"clock_in_at", "clock_out_at"}); err != nil {
		return web.Fail(err)
	}

	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := presentOne(r, entry, employee.Name, now, location)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(view)
}
