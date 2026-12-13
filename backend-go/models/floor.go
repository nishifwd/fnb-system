package models

import (
	"context"
	"time"

	"go.laravel.com/numeric"
	"go.laravel.com/str"
)

const QRTokenLength = 64

type FloorArea struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	SortOrder int64           `json:"sort_order" db:",default"`
	PositionX numeric.Decimal `json:"position_x" db:",default"`
	PositionY numeric.Decimal `json:"position_y" db:",default"`
	Width     numeric.Decimal `json:"width" db:",default"`
	Height    numeric.Decimal `json:"height" db:",default"`
	CreatedAt time.Time       `json:"-"`
	UpdatedAt time.Time       `json:"-"`
}

type FloorLayout struct {
	ID             int64           `json:"id"`
	EntranceSide   string          `json:"-" db:",default"`
	EntranceOffset numeric.Decimal `json:"-" db:",default"`
	EntranceX      numeric.Decimal `json:"entrance_x" db:",default"`
	EntranceY      numeric.Decimal `json:"entrance_y" db:",default"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`
}

type DiningTable struct {
	ID            int64           `json:"id"`
	FloorAreaID   *int64          `json:"floor_area_id"`
	Label         string          `json:"label"`
	Capacity      int64           `json:"capacity"`
	Shape         string          `json:"shape" db:",default"`
	Rotation      int64           `json:"rotation" db:",default"`
	PositionX     numeric.Decimal `json:"position_x" db:",default"`
	PositionY     numeric.Decimal `json:"position_y" db:",default"`
	QRToken       *string         `json:"-" db:"qr_token"`
	QREnabled     bool            `json:"qr_enabled" db:"qr_enabled,default"`
	ActiveVisitID *int64          `json:"active_visit_id"`
	CreatedAt     time.Time       `json:"-"`
	UpdatedAt     time.Time       `json:"-"`
}

func (t *DiningTable) Creating(ctx context.Context) error {
	if t.QRToken == nil {
		token := str.Random(QRTokenLength)
		t.QRToken = &token
	}

	return nil
}

type TableVisit struct {
	ID            int64      `json:"id"`
	DiningTableID int64      `json:"dining_table_id"`
	ClosedAt      *time.Time `json:"closed_at"`
	CreatedAt     time.Time  `json:"-"`
	UpdatedAt     time.Time  `json:"-"`
}
