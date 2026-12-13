package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:     fake.Name(),
		Email:    fake.Unique().Email(),
		Password: fake.Password(),
		Role:     models.RoleOwner,
	}
})

func Role(role string) func(*models.User) {
	return func(user *models.User) {
		user.Role = role
	}
}
