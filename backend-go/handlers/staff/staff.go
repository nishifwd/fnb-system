package staff

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type StoreStaff struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (f *StoreStaff) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleManager, models.RoleWaiter, models.RoleKitchen)),
		support.PasswordRules(&f.Password),
	)
}

// UpdateStaff edits a teammate's name, email and role. Role is ignored for the owner, who stays the owner.
type UpdateStaff struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
	staff *models.User
}

func (f *UpdateStaff) Rules() validation.Rules {
	rules := []validation.FieldRules{
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.staff)),
	}
	if f.staff == nil || f.staff.Role != models.RoleOwner {
		rules = append(rules, rule.Field(&f.Role, rule.Required, rule.In(models.RoleManager, models.RoleWaiter, models.RoleKitchen)))
	}

	return validation.For(f, rules...)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(users)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreStaff]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(user)
}

func Destroy(r *web.Request) *web.Response {
	staff, err := model.FromRoute[models.User](r, "staff")
	if err != nil {
		return web.Fail(err)
	}

	if staff.Role == models.RoleOwner || staff.ID == models.CurrentUser(r).ID {
		return web.JSON(map[string]string{"message": "The owner account cannot be removed."}).WithStatus(409)
	}

	if err := model.Delete(r, &staff); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Update(r *web.Request) *web.Response {
	staff, err := model.FromRoute[models.User](r, "staff")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateStaff{staff: &staff}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	role := staff.Role
	if staff.Role != models.RoleOwner {
		role = form.Role
	}
	if err := model.Update(r, &staff, db.Values{"name": form.Name, "email": form.Email, "role": role}); err != nil {
		return web.Fail(err)
	}

	return support.Data(staff)
}
