package ordering

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

const maxTotalCents = 9999999999

// Item is one requested order line, shared by the staff and customer order forms.
type Item struct {
	MenuItemID  int64   `json:"menu_item_id"`
	Quantity    int64   `json:"quantity"`
	Temperature *string `json:"temperature"`
	Sugar       *string `json:"sugar"`
	Ice         *string `json:"ice"`
	Size        *string `json:"size"`
	Remark      *string `json:"remark"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.MenuItemID, rule.Required, model.Exists[models.MenuItem]()),
		rule.Field(&i.Quantity, rule.Required, rule.Between(1, 20)),
		rule.Field(&i.Temperature, rule.In("hot", "iced")),
		rule.Field(&i.Sugar, rule.In("standard", "less", "more")),
		rule.Field(&i.Ice, rule.In("normal", "less", "none")),
		rule.Field(&i.Size, rule.In("small", "standard", "large")),
		rule.Field(&i.Remark, rule.Max(500)),
	)
}

type Placement struct {
	OrderType     string
	DiningTableID *int64
	PickupName    *string
	Note          *string
	Items         []Item
	// Creator is the staff member placing the order; nil for a guest scanning a table QR code.
	Creator        *models.User
	PublicOrderKey *string
	ExpectedCents  *int64
}

type orderLine struct {
	item        models.MenuItem
	quantity    int64
	preparation *models.Preparation
	remark      *string
}

// Place validates the requested lines against the menu and creates the order
// with its lines, seating the table first when a staff member orders for it.
func Place(ctx context.Context, placement Placement) (models.Order, error) {
	business, err := Business(ctx)
	if err != nil {
		return models.Order{}, err
	}
	if mode := ServiceModeOf(business); mode != DefaultServiceMode && mode != placement.OrderType {
		return models.Order{}, Invalid("order_type", "This order type is disabled in business settings.")
	}

	lines, totalCents, err := priceLines(ctx, placement.Items)
	if err != nil {
		return models.Order{}, err
	}
	if totalCents > maxTotalCents {
		return models.Order{}, Invalid("items", "The order total is too large.")
	}
	if placement.ExpectedCents != nil && totalCents != *placement.ExpectedCents {
		return models.Order{}, Invalid("expected_total", "Menu prices changed. Review the updated total before sending your order.")
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Order, error) {
		visitID, err := seatedVisit(ctx, placement)
		if err != nil {
			return models.Order{}, err
		}

		order := models.Order{
			DiningTableID:  placement.DiningTableID,
			TableVisitID:   visitID,
			Status:         models.OrderPlaced,
			Total:          FromCents(totalCents),
			Note:           placement.Note,
			OrderType:      placement.OrderType,
			PickupName:     placement.PickupName,
			Currency:       CurrencyOf(business),
			Source:         "customer_qr",
			PublicOrderKey: placement.PublicOrderKey,
		}
		if placement.Creator != nil {
			order.CreatedBy = &placement.Creator.ID
			order.Source = "staff"
		}
		if err := model.Create(ctx, &order); err != nil {
			return models.Order{}, err
		}

		items := make([]models.OrderItem, 0, len(lines))
		for _, line := range lines {
			item := models.OrderItem{
				OrderID:    order.ID,
				MenuItemID: &line.item.ID,
				Name:       line.item.Name,
				UnitPrice:  line.item.Price,
				Quantity:   line.quantity,
				LineTotal:  FromCents(Cents(line.item.Price) * line.quantity),
				Remark:     line.remark,
				IsDrink:    line.item.IsDrink,
				Status:     models.OrderPlaced,
			}
			if line.preparation != nil {
				item.Preparation = new(db.NewJSON(*line.preparation))
			}
			items = append(items, item)
		}

		return order, model.CreateMany(ctx, items)
	})
}

func seatedVisit(ctx context.Context, placement Placement) (*int64, error) {
	if placement.OrderType != models.DineIn {
		return nil, nil
	}

	table, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, *placement.DiningTableID)
	if err != nil {
		return nil, err
	}
	if placement.Creator != nil {
		visit, err := OpenVisit(ctx, table.ID)

		return &visit.ID, err
	}

	notSeated := Invalid("table", "This table is not seated yet. Ask staff to seat your table.")
	if table.ActiveVisitID == nil {
		return nil, notSeated
	}
	visit, err := model.Find[models.TableVisit](ctx, *table.ActiveVisitID)
	if err != nil {
		return nil, err
	}
	if visit.ClosedAt != nil {
		return nil, notSeated
	}

	return &visit.ID, nil
}

func priceLines(ctx context.Context, items []Item) ([]orderLine, int64, error) {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.MenuItemID)
	}
	menuItems, err := model.Query[models.MenuItem]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	categories, err := model.Query[models.MenuCategory]().WhereIn("id", menuCategoryIDs(menuItems)).Get(ctx)
	if err != nil {
		return nil, 0, err
	}

	menu := make(map[int64]models.MenuItem, len(menuItems))
	for _, item := range menuItems {
		menu[item.ID] = item
	}
	activeCategories := make(map[int64]bool, len(categories))
	for _, category := range categories {
		activeCategories[category.ID] = category.IsActive
	}

	lines := make([]orderLine, 0, len(items))
	var totalCents int64
	for index, requested := range items {
		item, found := menu[requested.MenuItemID]
		if !found || !item.IsAvailable || !activeCategories[item.MenuCategoryID] {
			return nil, 0, Invalid("items", "One or more menu items are unavailable.")
		}

		line := orderLine{item: item, quantity: requested.Quantity}
		if item.IsDrink {
			if line.preparation, err = drinkPreparation(item, requested, index); err != nil {
				return nil, 0, err
			}
			if requested.Remark != nil {
				return nil, 0, Invalid(fmt.Sprintf("items.%d.remark", index), "Item remarks are for food only.")
			}
		} else {
			if requested.Temperature != nil || requested.Sugar != nil || requested.Ice != nil || requested.Size != nil {
				return nil, 0, Invalid(fmt.Sprintf("items.%d", index), "Drink choices are not available for this item.")
			}
			line.remark = requested.Remark
		}

		totalCents += Cents(item.Price) * requested.Quantity
		lines = append(lines, line)
	}

	return lines, totalCents, nil
}

func menuCategoryIDs(items []models.MenuItem) []int64 {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.MenuCategoryID)
	}

	return ids
}

func drinkPreparation(item models.MenuItem, requested Item, index int) (*models.Preparation, error) {
	var options models.DrinkOptions
	if item.DrinkOptions != nil {
		options = item.DrinkOptions.V
	}

	choices := []struct {
		name    string
		enabled bool
		chosen  *string
	}{
		{"temperature", options.Temperature, requested.Temperature},
		{"sugar", options.Sugar, requested.Sugar},
		{"ice", options.Ice, requested.Ice},
	}
	hot := requested.Temperature != nil && *requested.Temperature == "hot"
	for _, choice := range choices {
		required := choice.enabled && (choice.name != "ice" || !hot)
		field := fmt.Sprintf("items.%d.%s", index, choice.name)
		if required && choice.chosen == nil {
			return nil, Invalid(field, fmt.Sprintf("Choose a %s option for this drink.", choice.name))
		}
		if !required && choice.chosen != nil {
			return nil, Invalid(field, fmt.Sprintf("This %s option is not available for this drink.", choice.name))
		}
	}

	size := "standard"
	if requested.Size != nil {
		size = *requested.Size
	}
	sizes := options.Sizes
	if sizes == nil {
		sizes = []string{"standard"}
	}
	if !slices.Contains(sizes, size) {
		return nil, Invalid(fmt.Sprintf("items.%d.size", index), "This size is not available for this drink.")
	}

	return &models.Preparation{
		Temperature: requested.Temperature,
		Sugar:       requested.Sugar,
		Ice:         requested.Ice,
		Size:        size,
	}, nil
}
