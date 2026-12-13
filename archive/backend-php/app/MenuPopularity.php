<?php

namespace App;

use App\Models\MenuItem;
use App\Models\OrderItem;

/**
 * Best sellers: the most ordered menu items that customers can still order.
 */
class MenuPopularity
{
    /**
     * @return list<string>
     */
    public static function topItemNames(int $limit = 5, int $days = 30): array
    {
        $available = MenuItem::query()->where('is_available', true)
            ->whereHas('category', fn ($query) => $query->where('is_active', true))
            ->pluck('name')->all();

        return OrderItem::query()
            ->join('orders', 'orders.id', '=', 'order_items.order_id')
            ->where('orders.created_at', '>=', now()->subDays($days))
            ->whereIn('order_items.name', $available)
            ->selectRaw('order_items.name as name, SUM(order_items.quantity) as ordered')
            ->groupBy('order_items.name')
            ->orderByDesc('ordered')->orderBy('order_items.name')
            ->limit($limit)->pluck('name')->all();
    }
}
