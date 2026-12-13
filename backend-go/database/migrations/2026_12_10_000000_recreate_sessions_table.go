package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

// The PHP app stored last_activity as an integer; the Go session store needs a timestamp.
func recreateSessionsTable(ctx context.Context) error {
	if err := schema.DropIfExists(ctx, "sessions"); err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
