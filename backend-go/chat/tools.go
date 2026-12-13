package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/booking"
	"app/models"
	"app/popularity"
)

const topItemsPeriod = "last 30 days"

type toolSpec struct {
	Type     string       `json:"type"`
	Function toolFunction `json:"function"`
}

type toolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  toolParameters `json:"parameters"`
}

type toolParameters struct {
	Type       string              `json:"type"`
	Properties map[string]property `json:"properties"`
	Required   []string            `json:"required"`
}

type property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

type errorResult struct {
	Error string `json:"error"`
}

type errorWithBooking struct {
	Error   string                `json:"error"`
	Booking booking.PublicSummary `json:"booking"`
}

type topItemsResult struct {
	Period           string   `json:"period"`
	MostOrderedFirst []string `json:"most_ordered_first"`
}

type noTopItemsResult struct {
	Result string `json:"result"`
}

type bookedResult struct {
	Booked  bool                  `json:"booked"`
	Booking booking.PublicSummary `json:"booking"`
}

type foundResult struct {
	Booking booking.PublicSummary `json:"booking"`
}

type cancelledResult struct {
	Cancelled bool                  `json:"cancelled"`
	Booking   booking.PublicSummary `json:"booking"`
}

// tools are the actions the model may request. Every rule is enforced here, never trusted to the model.
type tools struct {
	location   *time.Location
	created    *booking.PublicSummary
	references []string
}

func definitions() []toolSpec {
	date := property{"string", "Date in YYYY-MM-DD format, for example 2026-11-14"}
	clock := property{"string", "24-hour time in HH:MM format, for example 19:30"}
	partySize := property{"integer", "Number of people"}
	reference := property{"string", "The six character booking reference the customer gives you"}
	phone := property{"string", "Phone number used for the booking"}

	return []toolSpec{
		tool("get_top_items", "Get the most ordered menu items from the last 30 days. Use for best seller, popular, or recommendation questions.",
			map[string]property{"limit": {"integer", "How many items, 1 to 10. Default 5."}}, []string{}),
		tool("check_booking_availability", "Check if a table is free for a date, time, and party size. Always call this before create_booking.",
			map[string]property{"date": date, "time": clock, "party_size": partySize}, []string{"date", "time", "party_size"}),
		tool("create_booking", "Create a table booking. Only call after you repeated every detail and the customer clearly confirmed.",
			map[string]property{
				"customer_name":      {"string", "Customer name"},
				"phone":              {"string", "Customer phone number"},
				"date":               date,
				"time":               clock,
				"party_size":         partySize,
				"note":               {"string", "Optional special request, for example a baby chair"},
				"customer_confirmed": {"boolean", "true only if the customer said yes to your summary of the booking"},
			}, []string{"customer_name", "phone", "date", "time", "party_size", "customer_confirmed"}),
		tool("find_booking", "Look up an existing booking. Needs the booking reference and the phone number.",
			map[string]property{"reference": reference, "phone": phone}, []string{"reference", "phone"}),
		tool("cancel_booking", "Cancel an existing booking after the customer confirmed they want to cancel.",
			map[string]property{"reference": reference, "phone": phone}, []string{"reference", "phone"}),
	}
}

func tool(name, description string, properties map[string]property, required []string) toolSpec {
	return toolSpec{Type: "function", Function: toolFunction{
		Name:        name,
		Description: description,
		Parameters:  toolParameters{Type: "object", Properties: properties, Required: required},
	}}
}

// run executes one tool call and returns the JSON text to hand back to the model.
func (t *tools) run(ctx context.Context, name string, arguments any) (string, error) {
	result, err := t.dispatch(ctx, name, arguments)
	if err != nil {
		var input *web.InputError
		if !errors.As(err, &input) {
			return "", err
		}
		result = errorResult{firstMessage(input.Fields)}
	}

	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		return "", err
	}

	return strings.TrimSpace(encoded.String()), nil
}

func (t *tools) dispatch(ctx context.Context, name string, arguments any) (any, error) {
	switch name {
	case "get_top_items":
		return t.topItems(ctx, decodeArguments[topItemsArguments](arguments))
	case "check_booking_availability":
		return t.checkAvailability(ctx, decodeArguments[slotArguments](arguments))
	case "create_booking":
		return t.createBooking(ctx, decodeArguments[bookingArguments](arguments))
	case "find_booking":
		return t.findBooking(ctx, decodeArguments[lookupArguments](arguments))
	case "cancel_booking":
		return t.cancelBooking(ctx, decodeArguments[lookupArguments](arguments))
	}

	return errorResult{"Unknown tool " + name + "."}, nil
}

func (t *tools) topItems(ctx context.Context, arguments topItemsArguments) (any, error) {
	limit := popularity.DefaultLimit
	if arguments.Limit != nil {
		limit = max(1, min(10, int(*arguments.Limit)))
	}

	names, err := popularity.TopItemNames(ctx, limit, popularity.DefaultDays)
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return noTopItemsResult{"There is not enough order history yet to name best sellers."}, nil
	}

	return topItemsResult{topItemsPeriod, names}, nil
}

func (t *tools) checkAvailability(ctx context.Context, arguments slotArguments) (any, error) {
	slot := booking.Slot{PartySize: int(arguments.PartySize), Date: string(arguments.Date), Time: string(arguments.Time)}
	if invalid, err := invalidFields(ctx, &slot); invalid != nil || err != nil {
		return invalid, err
	}

	return booking.Check(ctx, slot)
}

func (t *tools) createBooking(ctx context.Context, arguments bookingArguments) (any, error) {
	if !arguments.CustomerConfirmed {
		return errorResult{"Repeat the booking details to the customer and ask them to confirm before booking."}, nil
	}
	if t.created != nil {
		return errorWithBooking{"A booking was already created in this reply.", *t.created}, nil
	}

	request := booking.Request{
		CustomerName: string(arguments.CustomerName),
		Phone:        string(arguments.Phone),
		PartySize:    int(arguments.PartySize),
		Date:         string(arguments.Date),
		Time:         string(arguments.Time),
		Note:         arguments.Note.pointer(),
	}
	if invalid, err := invalidFields(ctx, &request); invalid != nil || err != nil {
		return invalid, err
	}

	reservation, err := booking.Book(ctx, request, booking.SourceChatbot)
	if err != nil {
		return nil, err
	}

	summary := booking.PresentPublic(reservation, t.location)
	t.created = &summary
	t.references = append(t.references, reservation.Reference)

	return bookedResult{true, summary}, nil
}

func (t *tools) findBooking(ctx context.Context, arguments lookupArguments) (any, error) {
	reservation, err := t.lookupBooking(ctx, arguments)
	if err != nil {
		return nil, err
	}
	if reservation == nil {
		return errorResult{noMatchingBooking}, nil
	}
	return foundResult{booking.PresentPublic(*reservation, t.location)}, nil
}

func (t *tools) cancelBooking(ctx context.Context, arguments lookupArguments) (any, error) {
	reservation, err := t.lookupBooking(ctx, arguments)
	if err != nil {
		return nil, err
	}
	if reservation == nil {
		return errorResult{noMatchingBooking}, nil
	}
	if err := booking.Cancel(ctx, reservation); err != nil {
		return nil, err
	}

	return cancelledResult{true, booking.PresentPublic(*reservation, t.location)}, nil
}

func (t *tools) lookupBooking(ctx context.Context, arguments lookupArguments) (*models.Reservation, error) {
	reservation, err := booking.Find(ctx, string(arguments.Reference), string(arguments.Phone))
	if err == nil && reservation != nil {
		t.references = append(t.references, reservation.Reference)
	}
	return reservation, err
}

const noMatchingBooking = "No booking matches that reference and phone number."

// invalidFields returns an error result for the first failing rule, or nil when the form is valid.
func invalidFields[S any](ctx context.Context, form *S) (any, error) {
	failures, err := validation.Validate(ctx, form)
	if err != nil {
		return nil, err
	}
	if len(failures) == 0 {
		return nil, nil
	}

	return errorResult{firstMessage(failures)}, nil
}

func firstMessage(failures validation.Errors) string {
	for _, failure := range failures {
		if len(failure.Messages) > 0 {
			return failure.Messages[0]
		}
	}

	return "The details are not valid."
}

// Models often send numbers as strings and the other way round, so every argument decodes leniently.
type text string

func (s *text) UnmarshalJSON(data []byte) error {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil
	}

	switch typed := value.(type) {
	case string:
		*s = text(typed)
	case float64:
		*s = text(strconv.FormatFloat(typed, 'f', -1, 64))
	}

	return nil
}

func (s *text) pointer() *string {
	if s == nil || *s == "" {
		return nil
	}
	value := string(*s)

	return &value
}

type whole int

func (n *whole) UnmarshalJSON(data []byte) error {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil
	}

	switch typed := value.(type) {
	case float64:
		*n = whole(typed)
	case string:
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64); err == nil {
			*n = whole(parsed)
		}
	}

	return nil
}

type flag bool

func (f *flag) UnmarshalJSON(data []byte) error {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return nil
	}

	switch typed := value.(type) {
	case bool:
		*f = flag(typed)
	case string:
		*f = typed == "true"
	}

	return nil
}

type topItemsArguments struct {
	Limit *whole `json:"limit"`
}

type slotArguments struct {
	Date      text  `json:"date"`
	Time      text  `json:"time"`
	PartySize whole `json:"party_size"`
}

type bookingArguments struct {
	CustomerName      text  `json:"customer_name"`
	Phone             text  `json:"phone"`
	Date              text  `json:"date"`
	Time              text  `json:"time"`
	PartySize         whole `json:"party_size"`
	Note              *text `json:"note"`
	CustomerConfirmed flag  `json:"customer_confirmed"`
}

type lookupArguments struct {
	Reference text `json:"reference"`
	Phone     text `json:"phone"`
}

// decodeArguments reads a tool call's arguments, which arrive as an object or as text holding one.
// Arguments that are not an object decode to an empty value, so the tool reports what is missing.
func decodeArguments[T any](arguments any) T {
	var decoded T

	raw, ok := arguments.(string)
	if !ok {
		encoded, err := json.Marshal(arguments)
		if err != nil {
			return decoded
		}
		raw = string(encoded)
	}

	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		var empty T

		return empty
	}

	return decoded
}
