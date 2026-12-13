package files

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// Profile finds the single business profile row, failing with a 404 when it is missing.
func Profile(r *web.Request) (models.BusinessProfile, error) {
	return model.Find[models.BusinessProfile](r, 1)
}

// Serve streams a private profile image, or answers 404 when none is set.
func Serve(path *string) *web.Response {
	if path == nil || *path == "" {
		return web.Abort(404)
	}

	return web.DiskFile(storage.Use("local"), *path).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Content-Type-Options", "nosniff")
}

// Replace stores upload under directory, points column at it, then deletes the previous file.
func Replace(r *web.Request, profile *models.BusinessProfile, column, directory string, previous *string, upload *web.Upload) error {
	old := valueOf(previous)

	path, err := upload.Store(r, storage.Use("local"), directory)
	if err != nil {
		return err
	}

	if err := model.Update(r, profile, db.Values{column: path}); err != nil {
		return err
	}

	return deleteFile(r, old)
}

// Remove clears column and deletes the file it pointed at.
func Remove(r *web.Request, profile *models.BusinessProfile, column string, previous *string) error {
	old := valueOf(previous)

	if err := model.Update(r, profile, db.Values{column: nil}); err != nil {
		return err
	}

	return deleteFile(r, old)
}

func valueOf(path *string) string {
	if path == nil {
		return ""
	}

	return *path
}

func deleteFile(r *web.Request, path string) error {
	if path == "" {
		return nil
	}

	return storage.Use("local").Delete(r, path)
}
