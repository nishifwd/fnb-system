package models

import "time"

const (
	LeavePending   = "pending"
	LeaveApproved  = "approved"
	LeaveRejected  = "rejected"
	LeaveCancelled = "cancelled"
)

// LeaveType is a kind of leave with a yearly allowance. DaysPerYear nil means no limit (unpaid leave, say).
type LeaveType struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	DaysPerYear *int64    `json:"days_per_year"`
	IsPaid      bool      `json:"is_paid"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

// LeaveRequest is one request for time off. Days is the number of days counted against the allowance.
type LeaveRequest struct {
	ID           int64      `json:"id"`
	EmployeeID   int64      `json:"employee_id"`
	LeaveTypeID  int64      `json:"leave_type_id"`
	StartDate    string     `json:"start_date"`
	EndDate      string     `json:"end_date"`
	Days         int64      `json:"days"`
	Reason       *string    `json:"reason"`
	Status       string     `json:"status" db:",default"`
	DecisionNote *string    `json:"decision_note"`
	DecidedBy    *int64     `json:"-"`
	DecidedAt    *time.Time `json:"decided_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"-"`
}
