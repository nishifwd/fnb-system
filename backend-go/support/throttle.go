package support

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// Limit mirrors the named PHP rate limiters. When ByToken is set the count is
// kept per {token} route parameter and client IP, otherwise per client IP.
type Limit struct {
	PerMinute int
	Bucket    string
	ByToken   bool
}

var (
	CustomerCatalog = Limit{PerMinute: 60, Bucket: "customer-catalog", ByToken: true}
	MenuImages      = Limit{PerMinute: 240, Bucket: "menu-images"}
	CustomerOrders  = Limit{PerMinute: 10, Bucket: "customer-orders", ByToken: true}
	CustomerChat    = Limit{PerMinute: 10, Bucket: "customer-chat"}
	CustomerStatus  = Limit{PerMinute: 60, Bucket: "customer-status", ByToken: true}
	CustomerPayment = Limit{PerMinute: 10, Bucket: "customer-payment", ByToken: true}
	Kiosk           = Limit{PerMinute: 120, Bucket: "kiosk"}
	Login           = Limit{PerMinute: 5, Bucket: "login"}
)

func (l Limit) Handle(r *web.Request, next web.Next) *web.Response {
	throttle := middleware.ThrottlePerMinute(l.PerMinute).WithBucket(l.Bucket)
	key := r.IP()
	if l.ByToken {
		key = r.PathValue("token") + "|" + key
	}

	return throttle.WithKey(key).Handle(r, next)
}
