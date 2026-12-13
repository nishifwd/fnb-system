package ordering

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	DefaultCurrency     = "MYR"
	DefaultServiceMode  = "both"
	DefaultBusinessName = "F&B System"
)

// Business returns the single business profile, or nil before one exists.
func Business(ctx context.Context) (*models.BusinessProfile, error) {
	business, err := model.Query[models.BusinessProfile]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &business, nil
}

func CurrencyOf(business *models.BusinessProfile) string {
	if business == nil {
		return DefaultCurrency
	}

	return business.Currency
}

func ServiceModeOf(business *models.BusinessProfile) string {
	if business == nil {
		return DefaultServiceMode
	}

	return business.ServiceMode
}
