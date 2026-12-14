// Package leave lets staff request time off from their phone and managers approve or reject it.
package leave

import (
	"net/http"
	"strconv"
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

// Request is a leave request with the names a screen needs.
type Request struct {
	models.LeaveRequest
	EmployeeName string `json:"employee_name"`
	LeaveType    string `json:"leave_type"`
}

func present(r *web.Request, requests []models.LeaveRequest) ([]Request, error) {
	employees, err := model.Query[models.Employee]().Get(r)
	if err != nil {
		return nil, err
	}
	types, err := model.Query[models.LeaveType]().Get(r)
	if err != nil {
		return nil, err
	}
	names, kinds := map[int64]string{}, map[int64]string{}
	for _, employee := range employees {
		names[employee.ID] = employee.Name
	}
	for _, leaveType := range types {
		kinds[leaveType.ID] = leaveType.Name
	}

	views := make([]Request, 0, len(requests))
	for _, request := range requests {
		views = append(views, Request{LeaveRequest: request, EmployeeName: names[request.EmployeeID], LeaveType: kinds[request.LeaveTypeID]})
	}

	return views, nil
}

// ---- leave types (owner edits, managers read) ----

type TypeForm struct {
	Name        string `json:"name"`
	DaysPerYear *int64 `json:"days_per_year"`
	IsPaid      *bool  `json:"is_paid"`
	IsActive    *bool  `json:"is_active"`
}

func (f *TypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.DaysPerYear, rule.Min(int64(0)), rule.Max(int64(366))),
		rule.Field(&f.IsPaid, rule.Required),
		rule.Field(&f.IsActive, rule.Required),
	)
}

func TypesIndex(r *web.Request) *web.Response {
	if err := hr.EnsureLeaveTypes(r); err != nil {
		return web.Fail(err)
	}
	types, err := model.Query[models.LeaveType]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(types)
}

func TypeStore(r *web.Request) *web.Response {
	form, err := r.Validate[TypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	leaveType := models.LeaveType{Name: strings.TrimSpace(form.Name), DaysPerYear: form.DaysPerYear, IsPaid: *form.IsPaid, IsActive: *form.IsActive}
	if err := model.Create(r, &leaveType); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(leaveType)
}

func TypeUpdate(r *web.Request) *web.Response {
	leaveType, err := model.FromRoute[models.LeaveType](r, "leaveType")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TypeForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &leaveType, db.Values{
		"name": strings.TrimSpace(form.Name), "days_per_year": form.DaysPerYear,
		"is_paid": *form.IsPaid, "is_active": *form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(leaveType)
}

// ---- the manager's inbox ----

// Index returns every pending request, oldest first, and the most recent decisions.
func Index(r *web.Request) *web.Response {
	pending, err := model.Query[models.LeaveRequest]().WhereEq("status", models.LeavePending).OrderBy("start_date").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	decided, err := model.Query[models.LeaveRequest]().
		WhereIn("status", []string{models.LeaveApproved, models.LeaveRejected}).OrderByDesc("decided_at").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingViews, err := present(r, pending)
	if err != nil {
		return web.Fail(err)
	}
	decidedViews, err := present(r, decided)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]any{"pending": pendingViews, "decided": decidedViews})
}

type DecisionForm struct {
	Decision string  `json:"decision"`
	Note     *string `json:"note"`
}

func (f *DecisionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In(models.LeaveApproved, models.LeaveRejected)),
		rule.Field(&f.Note, rule.Max(300)),
	)
}

// Decide approves or rejects a pending request. Approving re-checks the allowance and clashes, because
// things may have changed since it was asked for.
func Decide(r *web.Request) *web.Response {
	request, err := model.FromRoute[models.LeaveRequest](r, "leaveRequest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DecisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if request.Status != models.LeavePending {
		return web.JSON(map[string]string{"message": "This request has already been " + request.Status + "."}).WithStatus(http.StatusConflict)
	}

	if form.Decision == models.LeaveApproved {
		if invalid := checkApproval(r, request); invalid != nil {
			return invalid
		}
	}

	now := date.Now(r)
	actor := models.CurrentUser(r)
	note := cleanNote(form.Note)
	err = model.Update(r, &request, db.Values{"status": form.Decision, "decision_note": note, "decided_by": actor.ID, "decided_at": now})
	if err != nil {
		return web.Fail(err)
	}
	if err := hr.Audit(r, &request.EmployeeID, "leave_"+form.Decision, nil); err != nil {
		return web.Fail(err)
	}

	views, err := present(r, []models.LeaveRequest{request})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(views[0])
}

func checkApproval(r *web.Request, request models.LeaveRequest) *web.Response {
	leaveType, err := model.Find[models.LeaveType](r, request.LeaveTypeID)
	if err != nil {
		return web.Fail(err)
	}
	if leaveType.DaysPerYear != nil {
		year, _ := time.Parse(time.DateOnly, request.StartDate)
		balances, err := hr.Balances(r, request.EmployeeID, year.Year())
		if err != nil {
			return web.Fail(err)
		}
		for _, balance := range balances {
			// Pending already includes this request, so only the approved days count against it here.
			if balance.Type.ID == leaveType.ID && balance.Entitled != nil && balance.Used+request.Days > *balance.Entitled {
				return web.Invalid("days", "Approving this would go over the yearly allowance for "+leaveType.Name+".")
			}
		}
	}
	clash, err := model.Query[models.LeaveRequest]().
		WhereEq("employee_id", request.EmployeeID).WhereNe("id", request.ID).WhereEq("status", models.LeaveApproved).
		WhereLe("start_date", request.EndDate).WhereGe("end_date", request.StartDate).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if clash {
		return web.Invalid("start_date", "This person already has approved leave on those dates.")
	}

	return nil
}

func cleanNote(note *string) *string {
	if note == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

// ---- the signed-in person's own leave ----

func ownEmployee(r *web.Request) (models.Employee, error) {
	return model.Query[models.Employee]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("is_active", true).First(r)
}

// Mine shows the person's balances for this year, the leave types they can ask for, and their requests.
func Mine(r *web.Request) *web.Response {
	if err := hr.EnsureLeaveTypes(r); err != nil {
		return web.Fail(err)
	}
	employee, err := ownEmployee(r)
	if db.IsNotFound(err) {
		return support.Data(map[string]any{"linked": false, "balances": []hr.Balance{}, "requests": []Request{}})
	}
	if err != nil {
		return web.Fail(err)
	}

	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}
	balances, err := hr.Balances(r, employee.ID, date.Now(r).In(location).Year())
	if err != nil {
		return web.Fail(err)
	}
	requests, err := model.Query[models.LeaveRequest]().WhereEq("employee_id", employee.ID).OrderByDesc("start_date").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	views, err := present(r, requests)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]any{"linked": true, "name": employee.Name, "balances": balances, "requests": views})
}

type RequestForm struct {
	LeaveTypeID int64   `json:"leave_type_id"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	Days        int64   `json:"days"`
	Reason      *string `json:"reason"`
}

func (f *RequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LeaveTypeID, rule.Required),
		rule.Field(&f.StartDate, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.EndDate, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Days, rule.Required, rule.Min(int64(1))),
		rule.Field(&f.Reason, rule.Max(300)),
	)
}

// Request asks for leave. The days are counted by the person (they know their own working days) but can
// never be more than the dates cover.
func Create(r *web.Request) *web.Response {
	form, err := r.Validate[RequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	employee, err := ownEmployee(r)
	if db.IsNotFound(err) {
		return web.JSON(map[string]string{"message": "Your login is not linked to an employee profile yet. Ask the owner to link it in HR."}).WithStatus(http.StatusConflict)
	}
	if err != nil {
		return web.Fail(err)
	}

	leaveType, err := model.Find[models.LeaveType](r, form.LeaveTypeID)
	if err != nil || !leaveType.IsActive {
		return web.Invalid("leave_type_id", "Choose one of the leave types listed.")
	}
	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}
	today := date.StartOfDay(date.Now(r).In(location))
	start, _ := time.ParseInLocation(time.DateOnly, form.StartDate, location)
	end, _ := time.ParseInLocation(time.DateOnly, form.EndDate, location)

	switch {
	case start.Before(today):
		return web.Invalid("start_date", "Leave cannot start in the past. Ask a manager to record leave that already happened.")
	case end.Before(start):
		return web.Invalid("end_date", "The end date must be on or after the start date.")
	case end.After(today.AddDate(1, 0, 0)):
		return web.Invalid("end_date", "Leave can only be requested up to a year ahead.")
	}
	span := int64(end.Sub(start).Hours()/24+0.5) + 1
	if form.Days > span {
		return web.Invalid("days", "You asked for more days than those dates cover.")
	}

	if clash, err := hr.Overlaps(r, employee.ID, form.StartDate, form.EndDate, 0); err != nil {
		return web.Fail(err)
	} else if clash {
		return web.Invalid("start_date", "You already have leave requested or approved on those dates.")
	}

	if leaveType.DaysPerYear != nil {
		balances, err := hr.Balances(r, employee.ID, start.Year())
		if err != nil {
			return web.Fail(err)
		}
		for _, balance := range balances {
			if balance.Type.ID == leaveType.ID && balance.Remaining != nil && form.Days > *balance.Remaining {
				return web.Invalid("days", leftMessage(leaveType.Name, *balance.Remaining))
			}
		}
	}

	request := models.LeaveRequest{
		EmployeeID: employee.ID, LeaveTypeID: leaveType.ID, StartDate: form.StartDate, EndDate: form.EndDate,
		Days: form.Days, Reason: cleanNote(form.Reason), Status: models.LeavePending,
	}
	if err := model.Create(r, &request); err != nil {
		return web.Fail(err)
	}

	views, err := present(r, []models.LeaveRequest{request})
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(views[0])
}

func leftMessage(name string, left int64) string {
	if left <= 0 {
		return "You have no " + strings.ToLower(name) + " left this year."
	}
	if left == 1 {
		return "You only have 1 day of " + strings.ToLower(name) + " left this year."
	}

	return "You only have " + itoa(left) + " days of " + strings.ToLower(name) + " left this year."
}

func itoa(value int64) string { return strconv.FormatInt(value, 10) }

// Cancel withdraws the person's own pending request.
func Cancel(r *web.Request) *web.Response {
	request, err := model.FromRoute[models.LeaveRequest](r, "leaveRequest")
	if err != nil {
		return web.Fail(err)
	}
	employee, err := ownEmployee(r)
	if err != nil || employee.ID != request.EmployeeID {
		return web.Abort(http.StatusNotFound)
	}
	if request.Status != models.LeavePending {
		return web.JSON(map[string]string{"message": "Only a request that is still waiting can be cancelled."}).WithStatus(http.StatusConflict)
	}
	if err := model.Update(r, &request, db.Values{"status": models.LeaveCancelled}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
