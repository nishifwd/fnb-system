<?php

namespace App;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\TableVisit;
use App\Models\User;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;
use Illuminate\Validation\ValidationException;

class OrderPlacement
{
    /**
     * @return array<string, array<int, mixed>>
     */
    public static function itemRules(): array
    {
        return [
            'items' => ['required', 'array', 'min:1', 'max:30'],
            'items.*.menu_item_id' => ['required', 'integer', 'exists:menu_items,id'],
            'items.*.quantity' => ['required', 'integer', 'between:1,20'],
            'items.*.temperature' => ['nullable', Rule::in(['hot', 'iced'])],
            'items.*.sugar' => ['nullable', Rule::in(['standard', 'less', 'more'])],
            'items.*.ice' => ['nullable', Rule::in(['normal', 'less', 'none'])],
            'items.*.size' => ['nullable', Rule::in(['small', 'standard', 'large'])],
            'items.*.remark' => ['nullable', 'string', 'max:500'],
        ];
    }

    /**
     * @param  array<string, mixed>  $data
     */
    public function create(array $data, ?User $creator = null, ?string $publicOrderKey = null, ?int $expectedTotalCents = null): Order
    {
        $business = BusinessProfile::query()->first();
        $serviceMode = $business?->service_mode ?? 'both';
        if ($serviceMode !== 'both' && $serviceMode !== $data['order_type']) {
            throw ValidationException::withMessages(['order_type' => 'This order type is disabled in business settings.']);
        }

        $menuItems = MenuItem::query()->with('category')
            ->whereIn('id', array_column($data['items'], 'menu_item_id'))->get()->keyBy('id');
        $lines = [];
        $totalCents = 0;

        foreach ($data['items'] as $index => $line) {
            $item = $menuItems->get($line['menu_item_id']);
            if (! $item?->is_available || ! $item->category?->is_active) {
                throw ValidationException::withMessages(['items' => 'One or more menu items are unavailable.']);
            }

            $preparation = $item->is_drink ? $this->drinkPreparation($item, $line, $index) : null;
            if (! $item->is_drink && (isset($line['temperature']) || isset($line['sugar']) || isset($line['ice']) || isset($line['size']))) {
                throw ValidationException::withMessages(["items.$index" => 'Drink choices are not available for this item.']);
            }
            if ($item->is_drink && isset($line['remark'])) {
                throw ValidationException::withMessages(["items.$index.remark" => 'Item remarks are for food only.']);
            }

            $unitCents = (int) round((float) $item->price * 100);
            $lineCents = $unitCents * $line['quantity'];
            $totalCents += $lineCents;
            $lines[] = [
                'menu_item_id' => $item->id,
                'name' => $item->name,
                'unit_price' => $item->price,
                'quantity' => $line['quantity'],
                'line_total' => number_format($lineCents / 100, 2, '.', ''),
                'preparation' => $preparation,
                'remark' => $item->is_drink ? null : ($line['remark'] ?? null),
                'is_drink' => $item->is_drink,
                'status' => Order::PLACED,
            ];
        }

        if ($totalCents > 9999999999) {
            throw ValidationException::withMessages(['items' => 'The order total is too large.']);
        }
        if ($expectedTotalCents !== null && $totalCents !== $expectedTotalCents) {
            throw ValidationException::withMessages(['expected_total' => 'Menu prices changed. Review the updated total before sending your order.']);
        }

        return DB::transaction(function () use ($data, $lines, $creator, $publicOrderKey, $totalCents, $business): Order {
            $visit = null;
            if ($data['order_type'] === Order::DINE_IN) {
                $table = DiningTable::query()->lockForUpdate()->findOrFail($data['dining_table_id']);
                $visit = $creator ? TableVisit::openFor($table) : $table->activeVisit;
                if (! $creator && (! $visit || $visit->closed_at)) {
                    throw ValidationException::withMessages(['table' => 'This table is not seated yet. Ask staff to seat your table.']);
                }
            }
            $order = Order::query()->create([
                'dining_table_id' => $data['dining_table_id'] ?? null,
                'table_visit_id' => $visit?->id,
                'created_by' => $creator?->id,
                'status' => Order::PLACED,
                'order_type' => $data['order_type'],
                'pickup_name' => $data['pickup_name'] ?? null,
                'total' => number_format($totalCents / 100, 2, '.', ''),
                'currency' => $business?->currency ?? 'MYR',
                'note' => $data['note'] ?? null,
                'source' => $creator ? 'staff' : 'customer_qr',
                'public_order_key' => $publicOrderKey,
            ]);
            $order->items()->createMany($lines);

            return $order;
        });
    }

    /**
     * @param  array<string, mixed>  $line
     * @return array{temperature: ?string, sugar: ?string, ice: ?string, size: string}
     */
    private function drinkPreparation(MenuItem $item, array $line, int $index): array
    {
        $options = $item->drink_options ?? [];
        foreach (['temperature', 'sugar', 'ice'] as $choice) {
            $enabled = $options[$choice] ?? false;
            $required = $enabled && ($choice !== 'ice' || ($line['temperature'] ?? null) !== 'hot');
            if ($required && ! isset($line[$choice])) {
                throw ValidationException::withMessages(["items.$index.$choice" => "Choose a $choice option for this drink."]);
            }
            if ((! $enabled || ! $required) && isset($line[$choice])) {
                throw ValidationException::withMessages(["items.$index.$choice" => "This $choice option is not available for this drink."]);
            }
        }

        $size = $line['size'] ?? 'standard';
        if (! in_array($size, $options['sizes'] ?? ['standard'], true)) {
            throw ValidationException::withMessages(["items.$index.size" => 'This size is not available for this drink.']);
        }

        return [
            'temperature' => $line['temperature'] ?? null,
            'sugar' => $line['sugar'] ?? null,
            'ice' => $line['ice'] ?? null,
            'size' => $size,
        ];
    }
}
