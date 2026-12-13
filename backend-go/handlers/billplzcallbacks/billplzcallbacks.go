// Package billplzcallbacks receives Billplz's server-to-server payment notice.
package billplzcallbacks

import (
	"io"
	"net/http"
	"net/url"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billplz"
	"app/models"
	"app/services"
)

// Store handles Billplz's callback: a form post signed with the X Signature key. Billplz repeats it
// until it gets a 200, so anything already handled answers 200 too.
func Store(r *web.Request) *web.Response {
	cfg := services.From(r).Billplz
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return web.Abortf(http.StatusBadRequest, "Unreadable callback.")
	}
	fields := make(map[string]string, len(values))
	for name := range values {
		fields[name] = values.Get(name)
	}
	if !cfg.Enabled() || !billplz.Valid(cfg.XSignatureKey, fields) {
		return web.Abortf(http.StatusForbidden, "Bad signature.")
	}

	payment, err := model.Query[models.OnlinePayment]().WhereEq("bill_id", fields["id"]).First(r)
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusNotFound, "Unknown bill.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if fields["paid"] == "true" {
		paid, _ := strconv.ParseInt(fields["paid_amount"], 10, 64)
		if err := billplz.Settle(r, payment, paid); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]bool{"ok": true})
}
