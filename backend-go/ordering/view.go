package ordering

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type OrderView struct {
	ID               int64            `json:"id"`
	DiningTableID    *int64           `json:"dining_table_id"`
	TableLabel       *string          `json:"table_label"`
	OrderType        string           `json:"order_type"`
	Source           string           `json:"source"`
	PickupName       *string          `json:"pickup_name"`
	CreatedBy        *int64           `json:"created_by"`
	Status           string           `json:"status"`
	Total            numeric.Decimal  `json:"total"`
	Currency         string           `json:"currency"`
	GrandTotal       *numeric.Decimal `json:"grand_total"`
	PaymentMethod    *string          `json:"payment_method"`
	PaymentReference *string          `json:"payment_reference"`
	PaidAt           *string          `json:"paid_at"`
	Note             *string          `json:"note"`
	CreatedAt        string           `json:"created_at"`
	Items            []ItemView       `json:"items"`
}

type ItemView struct {
	ID          int64               `json:"id"`
	MenuItemID  *int64              `json:"menu_item_id"`
	Name        string              `json:"name"`
	UnitPrice   numeric.Decimal     `json:"unit_price"`
	Quantity    int64               `json:"quantity"`
	LineTotal   numeric.Decimal     `json:"line_total"`
	Preparation *models.Preparation `json:"preparation"`
	Remark      *string             `json:"remark"`
	IsDrink     bool                `json:"is_drink"`
	Status      string              `json:"status"`
}

// Views builds the order resources, loading each order's table and items together.
func Views(ctx context.Context, orders []models.Order) ([]OrderView, error) {
	orderIDs := model.Keys(orders)
	var tableIDs []int64
	for _, order := range orders {
		if order.DiningTableID != nil {
			tableIDs = append(tableIDs, *order.DiningTableID)
		}
	}

	items, err := model.Query[models.OrderItem]().WhereIn("order_id", orderIDs).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	tables, err := model.Query[models.DiningTable]().WhereIn("id", tableIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	labels := make(map[int64]string, len(tables))
	for _, table := range tables {
		labels[table.ID] = table.Label
	}
	itemsByOrder := make(map[int64][]ItemView, len(orders))
	for _, item := range items {
		itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], itemView(item))
	}

	views := make([]OrderView, 0, len(orders))
	for _, order := range orders {
		view := orderView(order, itemsByOrder[order.ID])
		if order.DiningTableID != nil {
			if label, ok := labels[*order.DiningTableID]; ok {
				view.TableLabel = &label
			}
		}
		views = append(views, view)
	}

	return views, nil
}

func FindView(ctx context.Context, id int64) (OrderView, error) {
	order, err := model.Find[models.Order](ctx, id)
	if err != nil {
		return OrderView{}, err
	}
	return ViewOf(ctx, order)
}

func ViewOf(ctx context.Context, order models.Order) (OrderView, error) {
	views, err := Views(ctx, []models.Order{order})
	if err != nil {
		return OrderView{}, err
	}

	return views[0], nil
}

func orderView(order models.Order, items []ItemView) OrderView {
	if items == nil {
		items = []ItemView{}
	}

	return OrderView{
		ID:               order.ID,
		DiningTableID:    order.DiningTableID,
		OrderType:        order.OrderType,
		Source:           order.Source,
		PickupName:       order.PickupName,
		CreatedBy:        order.CreatedBy,
		Status:           order.Status,
		Total:            order.Total.Round(2),
		Currency:         order.Currency,
		GrandTotal:       RoundPointer(order.GrandTotal),
		PaymentMethod:    order.PaymentMethod,
		PaymentReference: order.PaymentReference,
		PaidAt:           ISOPointer(order.PaidAt),
		Note:             order.Note,
		CreatedAt:        ISO(order.CreatedAt),
		Items:            items,
	}
}

func itemView(item models.OrderItem) ItemView {
	var preparation *models.Preparation
	if item.Preparation != nil {
		stored := item.Preparation.V
		if stored.Size == "" {
			stored.Size = "standard"
		}
		preparation = &stored
	}

	return ItemView{
		ID:          item.ID,
		MenuItemID:  item.MenuItemID,
		Name:        item.Name,
		UnitPrice:   item.UnitPrice.Round(2),
		Quantity:    item.Quantity,
		LineTotal:   item.LineTotal.Round(2),
		Preparation: preparation,
		Remark:      item.Remark,
		IsDrink:     item.IsDrink,
		Status:      item.Status,
	}
}

type MenuEntry struct {
	ID           int64                         `json:"id"`
	Name         string                        `json:"name"`
	Description  *string                       `json:"description"`
	ImageURL     *string                       `json:"image_url"`
	Price        numeric.Decimal               `json:"price"`
	IsDrink      bool                          `json:"is_drink"`
	DrinkOptions *db.JSON[models.DrinkOptions] `json:"drink_options"`
	Category     string                        `json:"category"`
}

// OrderableMenu lists the available items in active categories as the ordering screens show them.
func OrderableMenu(ctx context.Context) ([]MenuEntry, error) {
	categories, err := model.Query[models.MenuCategory]().WhereEq("is_active", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
	}

	items, err := model.Query[models.MenuItem]().
		WhereEq("is_available", true).
		WhereIn("menu_category_id", model.Keys(categories)).
		OrderBy("menu_category_id").OrderBy("sort_order").OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	menu := make([]MenuEntry, 0, len(items))
	for _, item := range items {
		menu = append(menu, MenuEntry{
			ID:           item.ID,
			Name:         item.Name,
			Description:  item.Description,
			ImageURL:     item.ImageURL(),
			Price:        item.Price.Round(2),
			IsDrink:      item.IsDrink,
			DrinkOptions: item.DrinkOptions,
			Category:     names[item.MenuCategoryID],
		})
	}

	return menu, nil
}
