// Package myshifts lets any signed-in person see their own published shifts.
package myshifts

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/support"
)

const lookAheadDays = 28

// Index lists the signed-in person's published shifts from today on. A login that is not linked to an
// employee profile gets linked=false, so the screen can say so instead of looking broken.
func Index(r *web.Request) *web.Response {
	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	employee, err := model.Query[models.Employee]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("is_active", true).First(r)
	if db.IsNotFound(err) {
		return support.Data(map[string]any{"linked": false, "shifts": []models.Shift{}})
	}
	if err != nil {
		return web.Fail(err)
	}

	today := date.StartOfDay(date.Now(r).In(location))
	shifts, err := model.Query[models.Shift]().
		WhereEq("employee_id", employee.ID).WhereNotNull("published_at").
		WhereGe("work_date", today.Format(time.DateOnly)).
		WhereLe("work_date", today.AddDate(0, 0, lookAheadDays).Format(time.DateOnly)).
		OrderBy("work_date").OrderBy("start_time").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if shifts == nil {
		shifts = []models.Shift{}
	}

	return support.Data(map[string]any{"linked": true, "name": employee.Name, "shifts": shifts})
}
