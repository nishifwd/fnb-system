package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support"
)

// CreateOwner creates the first owner account.
type CreateOwner struct{}

type ownerAccount struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *ownerAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		support.PasswordRules(&f.Password),
	)
}

func (*CreateOwner) Name() string { return "staff:create-owner" }
func (*CreateOwner) Description() string {
	return "Create the first owner account with a private password prompt"
}

func (*CreateOwner) Run(ctx context.Context, c *console.Console) error {
	exists, err := model.Query[models.User]().WhereEq("role", models.RoleOwner).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		c.Error("An owner account already exists.")

		return console.Exit(1)
	}

	var account ownerAccount
	if account.Name, err = c.Ask(ctx, "Name"); err != nil {
		return err
	}
	if account.Email, err = c.Ask(ctx, "Email"); err != nil {
		return err
	}
	if account.Password, err = c.Secret(ctx, "Password (at least 12 characters)"); err != nil {
		return err
	}

	failed, err := validation.Validate(ctx, &account)
	if err != nil {
		return err
	}
	for _, messages := range failed.All() {
		c.Error(messages[0])

		return console.Exit(1)
	}

	hashed, err := hash.Make(ctx, account.Password)
	if err != nil {
		return err
	}

	owner := models.User{Name: account.Name, Email: account.Email, Password: hashed, Role: models.RoleOwner}
	if err := model.Create(ctx, &owner); err != nil {
		return err
	}

	c.Success("Owner account created.")

	return nil
}
