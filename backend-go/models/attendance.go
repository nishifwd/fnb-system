package models

import "time"

// KioskDevice is a shop tablet allowed to clock people in and out. Only a hash of its token is stored.
type KioskDevice struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"-"`
}

// AttendanceEntry is one stretch of work: clock in, then clock out. A manager correction keeps the
// first recorded times in the original_* columns, so the change can always be seen.
type AttendanceEntry struct {
	ID                 int64      `json:"id"`
	EmployeeID         int64      `json:"employee_id"`
	KioskDeviceID      *int64     `json:"kiosk_device_id"`
	ClockInAt          time.Time  `json:"clock_in_at"`
	ClockOutAt         *time.Time `json:"clock_out_at"`
	ClockInPhotoPath   *string    `json:"-"`
	ClockOutPhotoPath  *string    `json:"-"`
	OriginalClockInAt  *time.Time `json:"original_clock_in_at"`
	OriginalClockOutAt *time.Time `json:"original_clock_out_at"`
	CorrectedBy        *int64     `json:"corrected_by"`
	CorrectedAt        *time.Time `json:"corrected_at"`
	CorrectionReason   *string    `json:"correction_reason"`
	CreatedAt          time.Time  `json:"-"`
	UpdatedAt          time.Time  `json:"-"`
}
