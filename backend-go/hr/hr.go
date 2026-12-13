// Package hr holds the rules for HR data that more than one handler or command needs.
package hr

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

const (
	// PhotoRetentionDays is how long clock-in selfies are kept before they are deleted.
	PhotoRetentionDays = 90
	LongShift          = 12 * time.Hour
	VeryShort          = 5 * time.Minute

	FlagMissingClockOut = "missing_clock_out"
	FlagLongShift       = "long_shift"
	FlagVeryShort       = "very_short"
	FlagCorrected       = "corrected"
)

// Audit records who viewed or changed HR data. fields lists field names only, never values.
func Audit(ctx context.Context, employeeID *int64, action string, fields []string) error {
	entry := models.HrAuditEntry{EmployeeID: employeeID, Action: action}
	if actor := models.CurrentUser(ctx); actor != nil {
		entry.ActorID = &actor.ID
	}
	if len(fields) > 0 {
		joined := strings.Join(fields, ",")
		entry.Fields = &joined
	}

	return model.Create(ctx, &entry)
}

// Flags lists what a manager should look at on an entry, including how it compares with the published roster.
func Flags(entry models.AttendanceEntry, now time.Time, location *time.Location, plan Plan) []string {
	var flags []string

	end := now
	if entry.ClockOutAt != nil {
		end = *entry.ClockOutAt
	}
	worked := end.Sub(entry.ClockInAt)

	switch {
	case entry.ClockOutAt == nil && day(entry.ClockInAt, location) != day(now, location):
		flags = append(flags, FlagMissingClockOut)
	case worked > LongShift:
		flags = append(flags, FlagLongShift)
	case entry.ClockOutAt != nil && worked < VeryShort:
		flags = append(flags, FlagVeryShort)
	}
	flags = append(flags, rosterFlags(entry, plan, location)...)
	if entry.CorrectedAt != nil {
		flags = append(flags, FlagCorrected)
	}

	return flags
}

func day(t time.Time, location *time.Location) string {
	return t.In(location).Format(time.DateOnly)
}

// PrunePhotos deletes clock-in selfies older than PhotoRetentionDays and returns how many files were removed.
func PrunePhotos(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).AddDate(0, 0, -PhotoRetentionDays)
	removed := 0

	for _, side := range []struct{ at, path string }{
		{"clock_in_at", "clock_in_photo_path"},
		{"clock_out_at", "clock_out_photo_path"},
	} {
		entries, err := model.Query[models.AttendanceEntry]().WhereNotNull(side.path).WhereLt(side.at, cutoff).Get(ctx)
		if err != nil {
			return removed, err
		}

		for _, entry := range entries {
			path := entry.ClockInPhotoPath
			if side.path == "clock_out_photo_path" {
				path = entry.ClockOutPhotoPath
			}
			if path != nil {
				if err := storage.Use("local").Delete(ctx, *path); err != nil {
					return removed, err
				}
				removed++
			}
			if err := model.Update(ctx, &entry, db.Values{side.path: nil}); err != nil {
				return removed, err
			}
		}
	}

	return removed, nil
}
