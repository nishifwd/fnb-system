package kioskdevices

import (
	"crypto/rand"
	"encoding/hex"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/attendance"
	"app/hr"
	"app/models"
	"app/support"
)

type DeviceForm struct {
	Name string `json:"name"`
}

func (f *DeviceForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	devices, err := model.Query[models.KioskDevice]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(devices)
}

// Store registers a tablet. The token is returned once; only its hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[DeviceForm]()
	if err != nil {
		return web.Fail(err)
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	token := hex.EncodeToString(raw)

	device := models.KioskDevice{Name: strings.TrimSpace(form.Name), TokenHash: attendance.HashToken(token)}
	if err := model.Create(r, &device); err != nil {
		return web.Fail(err)
	}
	if err := hr.Audit(r, nil, "kiosk_registered", nil); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(map[string]any{"device": device, "token": token})
}

func Destroy(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.KioskDevice](r, "device")
	if err != nil {
		return web.Fail(err)
	}

	if device.RevokedAt == nil {
		if err := model.Update(r, &device, db.Values{"revoked_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
		if err := hr.Audit(r, nil, "kiosk_revoked", nil); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
