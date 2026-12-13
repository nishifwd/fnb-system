package models

import "time"

const (
	EmploymentFullTime = "full_time"
	EmploymentPartTime = "part_time"
	EmploymentContract = "contract"

	PayMonthly = "monthly"
	PayHourly  = "hourly"
)

// Employee is a person on the payroll. Not every employee has a login, so UserID is optional.
// IC number, bank details, pay rate and notes are sensitive; see handlers/employees for who may read them.
type Employee struct {
	ID                    int64      `json:"id"`
	UserID                *int64     `json:"user_id"`
	Name                  string     `json:"name"`
	Position              *string    `json:"position"`
	EmploymentType        string     `json:"employment_type"`
	PayBasis              string     `json:"pay_basis"`
	RateCents             int64      `json:"rate_cents"`
	Phone                 *string    `json:"phone"`
	EmergencyContactName  *string    `json:"emergency_contact_name"`
	EmergencyContactPhone *string    `json:"emergency_contact_phone"`
	ICNumber              *string    `json:"ic_number" db:"ic_number"`
	BankName              *string    `json:"bank_name"`
	BankAccount           *string    `json:"bank_account"`
	StartDate             *string    `json:"start_date"`
	EndDate               *string    `json:"end_date"`
	Notes                 *string    `json:"notes"`
	IsActive              bool       `json:"is_active"`
	PinHash               *string    `json:"-"`
	PinFailedAttempts     int64      `json:"-" db:",default"`
	PinLockedUntil        *time.Time `json:"-"`
	CreatedAt             time.Time  `json:"-"`
	UpdatedAt             time.Time  `json:"-"`
}

// HrAuditEntry records who looked at or changed sensitive HR data. Fields holds field names only, never values.
type HrAuditEntry struct {
	ID         int64     `json:"id"`
	ActorID    *int64    `json:"actor_id"`
	EmployeeID *int64    `json:"employee_id"`
	Action     string    `json:"action"`
	Fields     *string   `json:"fields"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"-"`
}
