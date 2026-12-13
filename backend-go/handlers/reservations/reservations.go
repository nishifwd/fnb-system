package reservations

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/support"
)

type UpdateStatus struct {
	Status string `json:"status"`
}

func (f *UpdateStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.ReservationSeated, models.ReservationCancelled, models.ReservationNoShow)),
	)
}

func Index(r *web.Request) *web.Response {
	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	day := date.StartOfDay(date.Now(r).In(location))
	if requested := strings.TrimSpace(r.URL.Query().Get("date")); requested != "" {
		day, err = time.ParseInLocation(time.DateOnly, requested, location)
		if err != nil || day.Format(time.DateOnly) != requested {
			return web.Invalid("date", "The date field must match the format Y-m-d.")
		}
	}

	reservations, err := model.Query[models.Reservation]().
		WhereGe("starts_at", day.UTC()).
		WhereLt("starts_at", day.AddDate(0, 0, 1).UTC()).
		OrderBy("starts_at").OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries, err := booking.PresentAll(r, reservations, location)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]any{
		"date":         day.Format(time.DateOnly),
		"reservations": summaries,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[booking.Request]()
	if err != nil {
		return web.Fail(err)
	}

	reservation, err := booking.Book(r, form, booking.SourceStaff)
	if err != nil {
		return web.Fail(err)
	}

	return present(r, reservation, true)
}

func Update(r *web.Request) *web.Response {
	reservation, err := model.FromRoute[models.Reservation](r, "reservation")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}

	if err := booking.UpdateStatus(r, &reservation, form.Status); err != nil {
		return web.Fail(err)
	}

	return present(r, reservation, false)
}

func present(r *web.Request, reservation models.Reservation, created bool) *web.Response {
	location, err := booking.Timezone(r)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := booking.Present(r, reservation, location)
	if err != nil {
		return web.Fail(err)
	}
	if created {
		return support.DataCreated(summary)
	}

	return support.Data(summary)
}
