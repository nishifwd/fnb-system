package paymentqr

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/handlers/business"
	"app/handlers/business/files"
	"app/support"
)

type Upload struct {
	QR *web.Upload `json:"qr"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		support.ImageRules(&f.QR),
	)
}

func Show(r *web.Request) *web.Response {
	profile, err := files.Profile(r)
	if err != nil {
		return web.Fail(err)
	}

	return files.Serve(profile.PaymentQRPath)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Upload]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := files.Profile(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := files.Replace(r, &profile, "payment_qr_path", "payment-qr", profile.PaymentQRPath, form.QR); err != nil {
		return web.Fail(err)
	}

	return support.Data(business.NewResource(profile))
}

func Destroy(r *web.Request) *web.Response {
	profile, err := files.Profile(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := files.Remove(r, &profile, "payment_qr_path", profile.PaymentQRPath); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
