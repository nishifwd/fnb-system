// Package booking is the table-reservation engine shared by the staff
// reservation screen and the customer chatbot.
package booking

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/ordering"
)

const (
	DurationMinutes = 90
	MaxDaysAhead    = 30

	SourceStaff   = "staff"
	SourceChatbot = "chatbot"

	referenceAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	startLayout       = "2006-01-02 15:04"
)

var (
	activeStatuses = []string{models.ReservationConfirmed, models.ReservationSeated}
	nonDigits      = regexp.MustCompile(`\D`)
)

// Request is a booking as the customer or staff describes it.
type Request struct {
	CustomerName string  `json:"customer_name"`
	Phone        string  `json:"phone"`
	PartySize    int     `json:"party_size"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	Note         *string `json:"note"`
}

func (f *Request) Rules() validation.Rules {
	fields := []validation.FieldRules{
		rule.Field(&f.CustomerName, rule.Required, rule.Max(100)),
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^\+?[0-9][0-9 \-]{6,19}$`)),
	}
	fields = append(fields, slotRules(&f.PartySize, &f.Date, &f.Time)...)
	fields = append(fields, rule.Field(&f.Note, rule.Max(500)))
	return validation.For(f, fields...)
}

// Slot is the date, time and party size an availability check needs.
type Slot struct {
	PartySize int    `json:"party_size"`
	Date      string `json:"date"`
	Time      string `json:"time"`
}

func (f *Slot) Rules() validation.Rules {
	return validation.For(f, slotRules(&f.PartySize, &f.Date, &f.Time)...)
}

func slotRules(partySize *int, day, clock *string) []validation.FieldRules {
	return []validation.FieldRules{
		rule.Field(partySize, rule.Required, rule.Between(1, 50)),
		rule.Field(day, rule.Required, rule.DateFormat("2006-01-02")),
		rule.Field(clock, rule.Required, rule.DateFormat("15:04")),
	}
}

type Availability struct {
	Available    bool     `json:"available"`
	Reason       *string  `json:"reason"`
	Alternatives []string `json:"alternatives"`
}

// Summary is a booking as staff see it.
type Summary struct {
	ID           int64   `json:"id"`
	Reference    string  `json:"reference"`
	CustomerName string  `json:"customer_name"`
	Phone        string  `json:"phone"`
	PartySize    int64   `json:"party_size"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	Day          string  `json:"day"`
	TableLabel   *string `json:"table_label"`
	Status       string  `json:"status"`
	Source       string  `json:"source"`
	Note         *string `json:"note"`
}

// PublicSummary is a booking as a customer sees it: no id, phone, table or source.
type PublicSummary struct {
	Reference    string  `json:"reference"`
	CustomerName string  `json:"customer_name"`
	PartySize    int64   `json:"party_size"`
	Date         string  `json:"date"`
	Time         string  `json:"time"`
	Day          string  `json:"day"`
	Status       string  `json:"status"`
	Note         *string `json:"note"`
}

// Check reports whether a table is free at the slot, with nearby times when it is not.
// A malformed date or time comes back as a *web.InputError.
func Check(ctx context.Context, slot Slot) (Availability, error) {
	var capacity tableCapacity
	business, start, problem, err := prepareSlot(ctx, slot, &capacity)
	if err != nil {
		return Availability{}, err
	}

	availability := Availability{Available: problem == nil, Alternatives: []string{}}
	if problem == nil {
		table, err := freeTable(ctx, start, slot.PartySize)
		if err != nil {
			return Availability{}, err
		}
		if table == nil {
			problem = &issue{field: "time", message: fullyBooked}
		}
	}
	if problem != nil {
		availability.Available = false
		availability.Reason = &problem.message
		if business != nil {
			availability.Alternatives, err = alternatives(ctx, business, start, slot.PartySize, &capacity)
			if err != nil {
				return Availability{}, err
			}
		}
	}

	return availability, nil
}

// Book assigns the smallest free table that fits and confirms the booking. Rule
// violations come back as a *web.InputError keyed to the offending field.
func Book(ctx context.Context, request Request, source string) (models.Reservation, error) {
	var capacity tableCapacity
	_, start, problem, err := prepareSlot(ctx, Slot{PartySize: request.PartySize, Date: request.Date, Time: request.Time}, &capacity)
	if err != nil {
		return models.Reservation{}, err
	}

	if problem != nil {
		return models.Reservation{}, problem.err()
	}

	var reservation models.Reservation
	err = db.Transaction(ctx, func(ctx context.Context) error {
		table, err := freeTable(ctx, start, request.PartySize)
		if err != nil {
			return err
		}
		if table == nil {
			return invalid("time", fullyBooked)
		}

		reference, err := newReference(ctx)
		if err != nil {
			return err
		}

		reservation = models.Reservation{
			Reference:     reference,
			CustomerName:  strings.TrimSpace(request.CustomerName),
			Phone:         strings.TrimSpace(request.Phone),
			PartySize:     int64(request.PartySize),
			StartsAt:      start.UTC(),
			EndsAt:        start.Add(DurationMinutes * time.Minute).UTC(),
			DiningTableID: &table.ID,
			Status:        models.ReservationConfirmed,
			Note:          request.Note,
			Source:        source,
		}

		return model.Create(ctx, &reservation)
	})

	return reservation, err
}

func prepareSlot(ctx context.Context, slot Slot, capacity *tableCapacity) (*models.BusinessProfile, time.Time, *issue, error) {
	business, err := models.FindBusinessProfile(ctx)
	if err != nil {
		return nil, time.Time{}, nil, err
	}
	start, err := localStart(business, slot.Date, slot.Time)
	if err != nil {
		return nil, time.Time{}, nil, err
	}
	problem, err := problemWith(ctx, business, start, slot.PartySize, capacity)
	return business, start, problem, err
}

// Find returns a booking only when both the reference and the phone number match; otherwise nil.
func Find(ctx context.Context, reference, phone string) (*models.Reservation, error) {
	reservation, err := model.Query[models.Reservation]().
		WhereEq("reference", strings.ToUpper(strings.TrimSpace(reference))).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if digits(phone) == "" || digits(reservation.Phone) != digits(phone) {
		return nil, nil
	}

	return &reservation, nil
}

// Cancel cancels a confirmed booking that has not started yet.
func Cancel(ctx context.Context, reservation *models.Reservation) error {
	if reservation.Status != models.ReservationConfirmed || date.IsPast(ctx, reservation.StartsAt) {
		return invalid("reference", "This booking can no longer be cancelled. Please call the restaurant.")
	}

	return model.Update(ctx, reservation, db.Values{"status": models.ReservationCancelled})
}

// UpdateStatus lets staff seat, cancel or no-show a confirmed booking; anything else is a 409.
func UpdateStatus(ctx context.Context, reservation *models.Reservation, status string) error {
	if reservation.Status != models.ReservationConfirmed {
		return web.Errorf(409, "Only confirmed bookings can be updated.")
	}

	return model.Update(ctx, reservation, db.Values{"status": status})
}

// Timezone is the restaurant's timezone, or the default one before a profile exists.
func Timezone(ctx context.Context) (*time.Location, error) {
	business, err := models.FindBusinessProfile(ctx)
	if err != nil {
		return nil, err
	}

	return models.BusinessLocation(business), nil
}

// Present describes a booking for staff, including the table label.
func Present(ctx context.Context, reservation models.Reservation, location *time.Location) (Summary, error) {
	summaries, err := PresentAll(ctx, []models.Reservation{reservation}, location)
	if err != nil {
		return Summary{}, err
	}

	return summaries[0], nil
}

func PresentAll(ctx context.Context, reservations []models.Reservation, location *time.Location) ([]Summary, error) {
	labels, err := tableLabels(ctx, reservations)
	if err != nil {
		return nil, err
	}

	summaries := make([]Summary, 0, len(reservations))
	for _, reservation := range reservations {
		public := PresentPublic(reservation, location)
		summary := Summary{
			ID:           reservation.ID,
			Reference:    public.Reference,
			CustomerName: public.CustomerName,
			Phone:        reservation.Phone,
			PartySize:    public.PartySize,
			Date:         public.Date,
			Time:         public.Time,
			Day:          public.Day,
			Status:       public.Status,
			Source:       reservation.Source,
			Note:         public.Note,
		}
		if reservation.DiningTableID != nil {
			if label, ok := labels[*reservation.DiningTableID]; ok {
				summary.TableLabel = &label
			}
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func PresentPublic(reservation models.Reservation, location *time.Location) PublicSummary {
	start := reservation.StartsAt.In(location)

	return PublicSummary{
		Reference:    reservation.Reference,
		CustomerName: reservation.CustomerName,
		PartySize:    reservation.PartySize,
		Date:         start.Format(time.DateOnly),
		Time:         start.Format("15:04"),
		Day:          start.Format("Monday, 2 January 2006"),
		Status:       reservation.Status,
		Note:         reservation.Note,
	}
}

const fullyBooked = "All suitable tables are already booked at that time."

type issue struct {
	field   string
	message string
}

func (i *issue) err() error {
	return invalid(i.field, i.message)
}

func invalid(field, message string) error {
	return ordering.Invalid(field, message)
}

func localStart(business *models.BusinessProfile, day, clock string) (time.Time, error) {
	start, err := time.ParseInLocation(startLayout, day+" "+clock, models.BusinessLocation(business))
	if err != nil || start.Format(startLayout) != day+" "+clock {
		return time.Time{}, invalid("date", "Use a real date (YYYY-MM-DD) and time (HH:MM).")
	}

	return start, nil
}

type tableCapacity struct {
	loaded  bool
	largest *int64
}

func problemWith(ctx context.Context, business *models.BusinessProfile, start time.Time, partySize int, capacity *tableCapacity) (*issue, error) {
	if business == nil {
		return &issue{"date", "Bookings are not available yet."}, nil
	}
	if business.ServiceMode == "takeaway" {
		return &issue{"date", "This restaurant is takeaway only, so table bookings are not available."}, nil
	}

	now := date.Now(ctx).In(business.Location())
	if !start.After(now) {
		return &issue{"time", "That time has already passed. Choose a later time."}, nil
	}
	if start.After(now.AddDate(0, 0, MaxDaysAhead)) {
		return &issue{"date", fmt.Sprintf("Bookings can only be made up to %d days ahead.", MaxDaysAhead)}, nil
	}

	open, closing, ok := business.HoursOn(start)
	if !ok {
		return &issue{"date", "The restaurant is closed on " + start.Format("Monday, 2 January") + "."}, nil
	}
	closeAt, err := time.ParseInLocation(startLayout, start.Format(time.DateOnly)+" "+closing, start.Location())
	if err != nil {
		return nil, fmt.Errorf("booking: closing time %q: %w", closing, err)
	}
	lastStart := closeAt.Add(-DurationMinutes * time.Minute)
	if start.Format("15:04") < open || start.After(lastStart) {
		return &issue{"time", fmt.Sprintf("On %s, bookings must start between %s and %s.", start.Format("Monday"), open, lastStart.Format("15:04"))}, nil
	}

	if !capacity.loaded {
		largest, err := model.Query[models.DiningTable]().Max[*int64](ctx, "capacity")
		if err != nil {
			return nil, err
		}
		capacity.largest = largest
		capacity.loaded = true
	}
	largest := capacity.largest
	if largest == nil || *largest == 0 {
		return &issue{"party_size", "No tables are set up for bookings yet."}, nil
	}
	if int64(partySize) > *largest {
		return &issue{"party_size", fmt.Sprintf("Our largest table seats %d people. Please call the restaurant for bigger groups.", *largest)}, nil
	}

	return nil, nil
}

func freeTable(ctx context.Context, start time.Time, partySize int) (*models.DiningTable, error) {
	end := start.Add(DurationMinutes * time.Minute)
	busy, err := model.Query[models.Reservation]().
		WhereIn("status", activeStatuses).
		WhereNotNull("dining_table_id").
		WhereLt("starts_at", end.UTC()).
		WhereGt("ends_at", start.UTC()).
		Pluck[int64](ctx, "dining_table_id")
	if err != nil {
		return nil, err
	}

	table, err := model.Query[models.DiningTable]().
		WhereGe("capacity", partySize).
		When(len(busy) > 0, func(q *model.Builder[models.DiningTable]) *model.Builder[models.DiningTable] {
			return q.WhereNotIn("id", busy)
		}).
		OrderBy("capacity").OrderBy("id").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &table, nil
}

func alternatives(ctx context.Context, business *models.BusinessProfile, start time.Time, partySize int, capacity *tableCapacity) ([]string, error) {
	times := []string{}
	for _, offset := range []int{30, -30, 60, -60, 90, -90, 120, -120} {
		candidate := start.Add(time.Duration(offset) * time.Minute)
		if candidate.Format(time.DateOnly) != start.Format(time.DateOnly) {
			continue
		}

		problem, err := problemWith(ctx, business, candidate, partySize, capacity)
		if err != nil {
			return nil, err
		}
		if problem == nil {
			table, err := freeTable(ctx, candidate, partySize)
			if err != nil {
				return nil, err
			}
			if table != nil {
				times = append(times, candidate.Format("15:04"))
			}
		}
		if len(times) == 3 {
			break
		}
	}

	slices.Sort(times)

	return times, nil
}

func newReference(ctx context.Context) (string, error) {
	for {
		reference := make([]byte, 6)
		for i := range reference {
			index, err := rand.Int(rand.Reader, big.NewInt(int64(len(referenceAlphabet))))
			if err != nil {
				return "", err
			}
			reference[i] = referenceAlphabet[index.Int64()]
		}

		taken, err := model.Query[models.Reservation]().WhereEq("reference", string(reference)).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return string(reference), nil
		}
	}
}

func tableLabels(ctx context.Context, reservations []models.Reservation) (map[int64]string, error) {
	var ids []int64
	for _, reservation := range reservations {
		if reservation.DiningTableID != nil {
			ids = append(ids, *reservation.DiningTableID)
		}
	}

	labels := map[int64]string{}
	if len(ids) == 0 {
		return labels, nil
	}

	tables, err := model.Query[models.DiningTable]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, table := range tables {
		labels[table.ID] = table.Label
	}

	return labels, nil
}

func digits(phone string) string {
	return nonDigits.ReplaceAllString(phone, "")
}
