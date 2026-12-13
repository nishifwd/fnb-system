package models

import "time"

// Shift is one planned stretch of work for an employee. Staff only see it once it is published.
// WorkDate is "2006-01-02" and the times are "15:04", all on the shop's own clock.
type Shift struct {
	ID          int64      `json:"id"`
	EmployeeID  int64      `json:"employee_id"`
	WorkDate    string     `json:"work_date"`
	StartTime   string     `json:"start_time"`
	EndTime     string     `json:"end_time"`
	Note        *string    `json:"note"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   time.Time  `json:"-"`
}
