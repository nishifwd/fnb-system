package models

import (
	"crypto/sha1"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type MenuCategory struct {
	KnowledgeHooks `db:"-" json:"-"`
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	SortOrder      int64     `json:"sort_order" db:",default"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"-"`
	UpdatedAt      time.Time `json:"-"`
}

type DrinkOptions struct {
	Temperature bool     `json:"temperature"`
	Sugar       bool     `json:"sugar"`
	Ice         bool     `json:"ice"`
	Sizes       []string `json:"sizes"`
}

type MenuItem struct {
	KnowledgeHooks `db:"-" json:"-"`
	ID             int64                  `json:"id"`
	MenuCategoryID int64                  `json:"menu_category_id"`
	Name           string                 `json:"name"`
	Description    *string                `json:"description"`
	Price          numeric.Decimal        `json:"price"`
	IsAvailable    bool                   `json:"is_available"`
	SortOrder      int64                  `json:"sort_order" db:",default"`
	IsDrink        bool                   `json:"is_drink" db:",default"`
	DrinkOptions   *db.JSON[DrinkOptions] `json:"drink_options"`
	ImagePath      *string                `json:"-"`
	CreatedAt      time.Time              `json:"-"`
	UpdatedAt      time.Time              `json:"-"`
}

func (i MenuItem) ImageURL() *string {
	if i.ImagePath == nil || *i.ImagePath == "" {
		return nil
	}

	url := fmt.Sprintf("/api/v1/items/%d/image?v=%x", i.ID, sha1.Sum([]byte(*i.ImagePath)))

	return &url
}
