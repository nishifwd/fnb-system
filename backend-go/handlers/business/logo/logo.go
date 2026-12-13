package logo

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/handlers/business"
	"app/handlers/business/files"
	"app/support"
)

type Upload struct {
	Logo *web.Upload `json:"logo"`
}

func (f *Upload) Rules() validation.Rules {
	return validation.For(f,
		support.ImageRules(&f.Logo),
	)
}

func Show(r *web.Request) *web.Response {
	profile, err := files.Profile(r)
	if err != nil {
		return web.Fail(err)
	}

	return files.Serve(profile.LogoPath)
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

	if err := files.Replace(r, &profile, "logo_path", "business-logos", profile.LogoPath, form.Logo); err != nil {
		return web.Fail(err)
	}

	return support.Data(business.NewResource(profile))
}

func Destroy(r *web.Request) *web.Response {
	profile, err := files.Profile(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := files.Remove(r, &profile, "logo_path", profile.LogoPath); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
