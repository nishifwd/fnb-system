package billingorders

import (
	"slices"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// historyQuery reads the optional filter and page parameters, failing with a
// 422 for bad values instead of silently dropping them.
func historyQuery(r *web.Request) (string, int, error) {
	query := r.URL.Query()
	var invalid validation.Errors

	filter := "all"
	if query.Has("filter") {
		filter = query.Get("filter")
		if !slices.Contains([]string{"all", "unpaid", "paid"}, filter) {
			invalid.Add("filter", "The selected filter is invalid.")
		}
	}

	page := 1
	if query.Has("page") {
		number, err := strconv.Atoi(query.Get("page"))
		switch {
		case err != nil:
			invalid.Add("page", "The page field must be an integer.")
		case number < 1:
			invalid.Add("page", "The page field must be at least 1.")
		default:
			page = number
		}
	}

	if len(invalid) > 0 {
		return "", 0, &web.InputError{Fields: invalid}
	}

	return filter, page, nil
}
