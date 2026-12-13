package tablebatches

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/floor"
	"app/models"
	"app/support"
)

const defaultPrefix = "Table"

// BatchForm creates several tables at once, ready for orders and QR printing, with no floor area.
type BatchForm struct {
	Count    int64  `json:"count"`
	Prefix   string `json:"prefix"`
	Capacity int64  `json:"capacity"`
}

func (f *BatchForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Count, rule.Required, rule.Between(1, 50)),
		rule.Field(&f.Prefix, rule.Max(40)),
		rule.Field(&f.Capacity, rule.Between(1, 20)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	prefix := strings.TrimSpace(form.Prefix)
	if prefix == "" {
		prefix = defaultPrefix
	}
	capacity := form.Capacity
	if capacity == 0 {
		capacity = 4
	}

	var created []models.DiningTable
	err = db.Transaction(r, func(ctx context.Context) error {
		existing, err := model.Query[models.DiningTable]().Get(ctx)
		if err != nil {
			return err
		}

		labels := make(map[string]bool, len(existing))
		next := nextNumber(existing, prefix)
		for _, table := range existing {
			labels[table.Label] = true
		}

		for range form.Count {
			label := fmt.Sprintf("%s %d", prefix, next)
			for labels[label] {
				next++
				label = fmt.Sprintf("%s %d", prefix, next)
			}
			next++
			labels[label] = true

			table := models.DiningTable{Label: label, Capacity: capacity, Shape: "round"}
			if err := model.Create(ctx, &table); err != nil {
				return err
			}
			created = append(created, table)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(floor.Tables(created))
}

// nextNumber continues after the highest "<prefix> <number>" label already in use.
func nextNumber(tables []models.DiningTable, prefix string) int {
	pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + ` (\d+)$`)
	highest := 0
	for _, table := range tables {
		if match := pattern.FindStringSubmatch(table.Label); match != nil {
			if number, err := strconv.Atoi(match[1]); err == nil && number > highest {
				highest = number
			}
		}
	}

	return highest + 1
}
