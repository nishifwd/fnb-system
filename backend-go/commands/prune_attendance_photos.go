package commands

import (
	"context"

	"go.laravel.com/console"

	"app/hr"
)

// PruneAttendancePhotos deletes clock-in selfies after the retention period. The scheduler runs it daily.
type PruneAttendancePhotos struct{}

func (*PruneAttendancePhotos) Name() string { return "hr:prune-attendance-photos" }
func (*PruneAttendancePhotos) Description() string {
	return "Delete clock-in and clock-out selfies older than the retention period"
}

func (*PruneAttendancePhotos) Run(ctx context.Context, c *console.Console) error {
	removed, err := hr.PrunePhotos(ctx)
	if err != nil {
		return err
	}

	c.Infof("Attendance photos deleted: %d", removed)

	return nil
}
