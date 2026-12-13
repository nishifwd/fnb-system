package ordering

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Invalid is the error equivalent of ValidationException::withMessages for one field.
func Invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}
