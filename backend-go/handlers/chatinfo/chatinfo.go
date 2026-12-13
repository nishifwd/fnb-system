package chatinfo

import (
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type Info struct {
	BusinessName    string  `json:"business_name"`
	BrandColor      string  `json:"brand_color"`
	Phone           *string `json:"phone"`
	BookingsEnabled bool    `json:"bookings_enabled"`
}

func Show(r *web.Request) *web.Response {
	business, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}

	info := Info{BusinessName: "F&B System", BrandColor: "#173e31"}
	if business != nil {
		info.BusinessName = business.Name
		info.BrandColor = business.BrandColor
		info.Phone = business.Phone
		info.BookingsEnabled = business.ServiceMode != "takeaway"
	}

	return support.Data(info)
}
