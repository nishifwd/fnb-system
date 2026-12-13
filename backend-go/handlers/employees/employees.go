package employees

import (
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/hr"
	"app/models"
	"app/support"
)

// sensitiveFields are only sent to people who may manage HR, and every read or change of them is audited.
var sensitiveFields = []string{"rate_cents", "ic_number", "bank_name", "bank_account", "notes"}

type EmployeeForm struct {
	Name                  string  `json:"name"`
	UserID                *int64  `json:"user_id"`
	Position              *string `json:"position"`
	EmploymentType        string  `json:"employment_type"`
	PayBasis              string  `json:"pay_basis"`
	RateCents             int64   `json:"rate_cents"`
	Phone                 *string `json:"phone"`
	EmergencyContactName  *string `json:"emergency_contact_name"`
	EmergencyContactPhone *string `json:"emergency_contact_phone"`
	ICNumber              *string `json:"ic_number"`
	BankName              *string `json:"bank_name"`
	BankAccount           *string `json:"bank_account"`
	StartDate             *string `json:"start_date"`
	EndDate               *string `json:"end_date"`
	Notes                 *string `json:"notes"`
	IsActive              *bool   `json:"is_active"`
}

func (f *EmployeeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Position, rule.Max(120)),
		rule.Field(&f.EmploymentType, rule.Required, rule.In(models.EmploymentFullTime, models.EmploymentPartTime, models.EmploymentContract)),
		rule.Field(&f.PayBasis, rule.Required, rule.In(models.PayMonthly, models.PayHourly)),
		rule.Field(&f.RateCents, rule.Min(int64(0)), rule.Max(int64(100000000))),
		rule.Field(&f.Phone, rule.Max(40)),
		rule.Field(&f.EmergencyContactName, rule.Max(255)),
		rule.Field(&f.EmergencyContactPhone, rule.Max(40)),
		rule.Field(&f.ICNumber, rule.Max(40)),
		rule.Field(&f.BankName, rule.Max(120)),
		rule.Field(&f.BankAccount, rule.Max(60)),
		rule.Field(&f.StartDate, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.EndDate, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Notes, rule.Max(3000)),
	)
}

func Index(r *web.Request) *web.Response {
	employees, err := model.Query[models.Employee]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	emails, err := loginEmails(r)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]map[string]any, 0, len(employees))
	for _, employee := range employees {
		resources = append(resources, summary(employee, emails))
	}

	return support.Data(resources)
}

func Show(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r, "employee")
	if err != nil {
		return web.Fail(err)
	}

	emails, err := loginEmails(r)
	if err != nil {
		return web.Fail(err)
	}

	if !canSeeSensitive(r) {
		return support.Data(summary(employee, emails))
	}

	if err := audit(r, employee.ID, "viewed", sensitiveFields); err != nil {
		return web.Fail(err)
	}

	return support.Data(detail(employee, emails))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EmployeeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := check(r, form, 0); invalid != nil {
		return invalid
	}

	employee := models.Employee{IsActive: true}
	apply(&employee, form)
	if err := model.Create(r, &employee); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, employee.ID, "created", nil); err != nil {
		return web.Fail(err)
	}

	emails, err := loginEmails(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(detail(employee, emails))
}

func Update(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r, "employee")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EmployeeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := check(r, form, employee.ID); invalid != nil {
		return invalid
	}

	before := employee
	updated := employee
	apply(&updated, form)
	err = model.Update(r, &employee, db.Values{
		"user_id":                 updated.UserID,
		"name":                    updated.Name,
		"position":                updated.Position,
		"employment_type":         updated.EmploymentType,
		"pay_basis":               updated.PayBasis,
		"rate_cents":              updated.RateCents,
		"phone":                   updated.Phone,
		"emergency_contact_name":  updated.EmergencyContactName,
		"emergency_contact_phone": updated.EmergencyContactPhone,
		"ic_number":               updated.ICNumber,
		"bank_name":               updated.BankName,
		"bank_account":            updated.BankAccount,
		"start_date":              updated.StartDate,
		"end_date":                updated.EndDate,
		"notes":                   updated.Notes,
		"is_active":               updated.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit(r, employee.ID, "updated", changedFields(before, employee)); err != nil {
		return web.Fail(err)
	}

	emails, err := loginEmails(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(detail(employee, emails))
}

func Destroy(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r, "employee")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &employee); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, employee.ID, "deleted", nil); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// ImportStaff adds an employee record for every login that does not have one yet.
func ImportStaff(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	existing, err := model.Query[models.Employee]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	linked := map[int64]bool{}
	for _, employee := range existing {
		if employee.UserID != nil {
			linked[*employee.UserID] = true
		}
	}

	created := 0
	for _, user := range users {
		if linked[user.ID] {
			continue
		}

		id := user.ID
		position := strings.ToUpper(user.Role[:1]) + user.Role[1:]
		employee := models.Employee{
			UserID: &id, Name: user.Name, Position: &position,
			EmploymentType: models.EmploymentFullTime, PayBasis: models.PayMonthly, IsActive: true,
		}
		if err := model.Create(r, &employee); err != nil {
			return web.Fail(err)
		}
		if err := audit(r, employee.ID, "created", nil); err != nil {
			return web.Fail(err)
		}
		created++
	}

	return support.Data(map[string]int{"created": created})
}

func check(r *web.Request, form EmployeeForm, self int64) *web.Response {
	if form.StartDate != nil && form.EndDate != nil && *form.EndDate < *form.StartDate {
		return web.Invalid("end_date", "The end date must be on or after the start date.")
	}

	if form.UserID == nil {
		return nil
	}

	if _, err := model.Find[models.User](r, *form.UserID); err != nil {
		return web.Invalid("user_id", "That login does not exist.")
	}

	taken, err := model.Query[models.Employee]().WhereEq("user_id", *form.UserID).WhereNe("id", self).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("user_id", "That login already belongs to another employee.")
	}

	return nil
}

func apply(employee *models.Employee, form EmployeeForm) {
	employee.UserID = form.UserID
	employee.Name = strings.TrimSpace(form.Name)
	employee.Position = clean(form.Position)
	employee.EmploymentType = form.EmploymentType
	employee.PayBasis = form.PayBasis
	employee.RateCents = form.RateCents
	employee.Phone = clean(form.Phone)
	employee.EmergencyContactName = clean(form.EmergencyContactName)
	employee.EmergencyContactPhone = clean(form.EmergencyContactPhone)
	employee.ICNumber = clean(form.ICNumber)
	employee.BankName = clean(form.BankName)
	employee.BankAccount = clean(form.BankAccount)
	employee.StartDate = clean(form.StartDate)
	employee.EndDate = clean(form.EndDate)
	employee.Notes = clean(form.Notes)
	if form.IsActive != nil {
		employee.IsActive = *form.IsActive
	}
}

func clean(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func canSeeSensitive(r *web.Request) bool {
	return auth.Authorize(r, models.ManageHR()) == nil
}

func loginEmails(r *web.Request) (map[int64]string, error) {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return nil, err
	}
	emails := make(map[int64]string, len(users))
	for _, user := range users {
		emails[user.ID] = user.Email
	}
	return emails, nil
}

func summary(employee models.Employee, emails map[int64]string) map[string]any {
	resource := map[string]any{
		"id":                      employee.ID,
		"user_id":                 employee.UserID,
		"login_email":             nil,
		"name":                    employee.Name,
		"position":                employee.Position,
		"employment_type":         employee.EmploymentType,
		"pay_basis":               employee.PayBasis,
		"phone":                   employee.Phone,
		"emergency_contact_name":  employee.EmergencyContactName,
		"emergency_contact_phone": employee.EmergencyContactPhone,
		"start_date":              employee.StartDate,
		"end_date":                employee.EndDate,
		"is_active":               employee.IsActive,
		"sensitive":               false,
		"has_pin":                 employee.PinHash != nil,
	}
	if employee.UserID != nil {
		if email, ok := emails[*employee.UserID]; ok {
			resource["login_email"] = email
		}
	}
	return resource
}

func detail(employee models.Employee, emails map[int64]string) map[string]any {
	resource := summary(employee, emails)
	resource["sensitive"] = true
	resource["rate_cents"] = employee.RateCents
	resource["ic_number"] = employee.ICNumber
	resource["bank_name"] = employee.BankName
	resource["bank_account"] = employee.BankAccount
	resource["notes"] = employee.Notes
	return resource
}

func changedFields(before, after models.Employee) []string {
	var changed []string
	add := func(name string, differs bool) {
		if differs {
			changed = append(changed, name)
		}
	}
	same := func(a, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

	add("name", before.Name != after.Name)
	add("position", !same(before.Position, after.Position))
	add("employment_type", before.EmploymentType != after.EmploymentType)
	add("pay_basis", before.PayBasis != after.PayBasis)
	add("rate_cents", before.RateCents != after.RateCents)
	add("phone", !same(before.Phone, after.Phone))
	add("emergency_contact_name", !same(before.EmergencyContactName, after.EmergencyContactName))
	add("emergency_contact_phone", !same(before.EmergencyContactPhone, after.EmergencyContactPhone))
	add("ic_number", !same(before.ICNumber, after.ICNumber))
	add("bank_name", !same(before.BankName, after.BankName))
	add("bank_account", !same(before.BankAccount, after.BankAccount))
	add("start_date", !same(before.StartDate, after.StartDate))
	add("end_date", !same(before.EndDate, after.EndDate))
	add("notes", !same(before.Notes, after.Notes))
	add("is_active", before.IsActive != after.IsActive)
	add("user_id", (before.UserID == nil) != (after.UserID == nil) || (before.UserID != nil && *before.UserID != *after.UserID))
	return changed
}

func audit(r *web.Request, employeeID int64, action string, fields []string) error {
	return hr.Audit(r, &employeeID, action, fields)
}
