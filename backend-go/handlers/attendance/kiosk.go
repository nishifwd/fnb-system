package attendance

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

const (
	KioskHeader    = "X-Kiosk-Token"
	maxPinFailures = 5
	pinLockMinutes = 15
)

// HashToken is how a kiosk token is stored: the token itself is shown once and never saved.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// kioskDevice finds the registered, unrevoked tablet that sent this request.
func kioskDevice(r *web.Request) (models.KioskDevice, *web.Response) {
	token := r.Header.Get(KioskHeader)
	if token == "" {
		return models.KioskDevice{}, web.JSON(map[string]string{"message": "This device is not set up as the clock-in tablet."}).WithStatus(401)
	}

	device, err := model.Query[models.KioskDevice]().WhereEq("token_hash", HashToken(token)).WhereNull("revoked_at").First(r)
	if err != nil {
		return models.KioskDevice{}, web.JSON(map[string]string{"message": "This device is not set up as the clock-in tablet."}).WithStatus(401)
	}

	now := date.Now(r)
	if err := model.Update(r, &device, db.Values{"last_seen_at": now}); err != nil {
		return models.KioskDevice{}, web.Fail(err)
	}

	return device, nil
}

type KioskPerson struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	ClockedIn bool   `json:"clocked_in"`
}

// KioskPeople lists who can clock in on the tablet: active employees that have a PIN. Names only.
func KioskPeople(r *web.Request) *web.Response {
	device, denied := kioskDevice(r)
	if denied != nil {
		return denied
	}

	employees, err := model.Query[models.Employee]().WhereEq("is_active", true).WhereNotNull("pin_hash").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	open, err := model.Query[models.AttendanceEntry]().WhereNull("clock_out_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	clockedIn := map[int64]bool{}
	for _, entry := range open {
		clockedIn[entry.EmployeeID] = true
	}

	people := make([]KioskPerson, 0, len(employees))
	for _, employee := range employees {
		people = append(people, KioskPerson{ID: employee.ID, Name: employee.Name, ClockedIn: clockedIn[employee.ID]})
	}

	return support.Data(map[string]any{"device": device.Name, "people": people})
}

type Punch struct {
	EmployeeID int64       `json:"employee_id"`
	Pin        string      `json:"pin"`
	Action     string      `json:"action"`
	Photo      *web.Upload `json:"photo"`
}

func (f *Punch) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EmployeeID, rule.Required),
		rule.Field(&f.Pin, rule.Required, rule.Max(20)),
		rule.Field(&f.Action, rule.Required, rule.In("in", "out")),
		support.ImageRules(&f.Photo),
	)
}

// KioskPunch clocks one person in or out. It needs the registered tablet, the person's PIN and a selfie.
// The time is always the server's.
func KioskPunch(r *web.Request) *web.Response {
	device, denied := kioskDevice(r)
	if denied != nil {
		return denied
	}

	form, err := r.Validate[Punch]()
	if err != nil {
		return web.Fail(err)
	}

	wrong := web.Invalid("pin", "That PIN is not correct.")
	employee, err := model.Find[models.Employee](r, form.EmployeeID)
	if err != nil || !employee.IsActive || employee.PinHash == nil {
		return wrong
	}

	now := date.Now(r)
	if employee.PinLockedUntil != nil && employee.PinLockedUntil.After(now) {
		minutes := int(employee.PinLockedUntil.Sub(now).Minutes()) + 1

		return web.JSON(map[string]string{"message": "Too many wrong PINs. Try again in " + strconv.Itoa(minutes) + " minutes, or ask a manager."}).WithStatus(423)
	}

	if !hash.Check(form.Pin, *employee.PinHash) {
		failures := employee.PinFailedAttempts + 1
		values := db.Values{"pin_failed_attempts": failures}
		if failures >= maxPinFailures {
			values = db.Values{"pin_failed_attempts": 0, "pin_locked_until": now.Add(pinLockMinutes * time.Minute)}
		}
		if err := model.Update(r, &employee, values); err != nil {
			return web.Fail(err)
		}

		return wrong
	}

	if employee.PinFailedAttempts != 0 || employee.PinLockedUntil != nil {
		if err := model.Update(r, &employee, db.Values{"pin_failed_attempts": 0, "pin_locked_until": nil}); err != nil {
			return web.Fail(err)
		}
	}

	open, err := model.Query[models.AttendanceEntry]().WhereEq("employee_id", employee.ID).WhereNull("clock_out_at").OrderByDesc("clock_in_at").First(r)
	hasOpen := err == nil
	if hasOpen && form.Action == "in" {
		return web.JSON(map[string]string{"message": employee.Name + " is already clocked in."}).WithStatus(409)
	}
	if !hasOpen && form.Action == "out" {
		return web.JSON(map[string]string{"message": employee.Name + " is not clocked in."}).WithStatus(409)
	}

	photo, err := form.Photo.Store(r, storage.Use("local"), "attendance-photos")
	if err != nil {
		return web.Fail(err)
	}

	if form.Action == "in" {
		entry := models.AttendanceEntry{EmployeeID: employee.ID, KioskDeviceID: &device.ID, ClockInAt: now, ClockInPhotoPath: &photo}
		if err := model.Create(r, &entry); err != nil {
			return web.Fail(err)
		}
	} else {
		err := model.Update(r, &open, db.Values{"clock_out_at": now, "clock_out_photo_path": photo})
		if err != nil {
			return web.Fail(err)
		}
	}

	return support.Data(map[string]any{"action": form.Action, "name": employee.Name, "at": now})
}
