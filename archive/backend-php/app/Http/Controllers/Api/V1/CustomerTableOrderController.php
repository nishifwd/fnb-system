<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\MenuItem;
use App\Models\Order;
use App\OrderPlacement;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\ValidationException;

class CustomerTableOrderController extends Controller
{
    public function catalog(string $token): JsonResponse
    {
        $table = $this->availableTable($token);
        $business = BusinessProfile::query()->first();
        $menu = MenuItem::query()->with('category')
            ->where('is_available', true)
            ->whereHas('category', fn ($query) => $query->where('is_active', true))
            ->orderBy('menu_category_id')->orderBy('sort_order')->get()
            ->map(fn (MenuItem $item): array => [
                'id' => $item->id,
                'name' => $item->name,
                'description' => $item->description,
                'image_url' => $item->imageUrl(),
                'price' => $item->price,
                'is_drink' => $item->is_drink,
                'drink_options' => $item->drink_options,
                'category' => $item->category->name,
            ]);

        return response()->json(['data' => [
            'business_name' => $business?->name ?? 'F&B System',
            'table' => ['label' => $table->label, 'visit_open' => $table->active_visit_id !== null],
            'currency' => $business?->currency ?? 'MYR',
            'menu' => $menu,
        ]]);
    }

    public function store(Request $request, string $token, OrderPlacement $placement): JsonResponse
    {
        $table = $this->availableTable($token);
        $data = $request->validate(array_merge([
            'note' => ['nullable', 'string', 'max:1000'],
            'order_key' => ['required', 'uuid'],
            'expected_total' => ['required', 'numeric', 'min:0', 'max:99999999.99', 'decimal:0,2'],
        ], OrderPlacement::itemRules()));

        $existing = Order::query()->where('public_order_key', $data['order_key'])->first();
        if ($existing) {
            return $this->existingOrder($existing, $table);
        }

        try {
            $order = $placement->create([
                'order_type' => Order::DINE_IN,
                'dining_table_id' => $table->id,
                'note' => $data['note'] ?? null,
                'items' => $data['items'],
            ], null, $data['order_key'], (int) round((float) $data['expected_total'] * 100));
        } catch (UniqueConstraintViolationException $exception) {
            $existing = Order::query()->where('public_order_key', $data['order_key'])->first();
            if (! $existing) {
                throw $exception;
            }

            return $this->existingOrder($existing, $table);
        }

        return response()->json(['data' => $this->summary($order)], 201);
    }

    public function status(string $token, string $orderKey): JsonResponse
    {
        $table = $this->tableForToken($token);
        $order = Order::query()->where('dining_table_id', $table->id)
            ->where('public_order_key', $orderKey)->firstOrFail();

        return response()->json(['data' => $this->summary($order)]);
    }

    private function tableForToken(string $token): DiningTable
    {
        return DiningTable::query()->where('qr_token', $token)->firstOrFail();
    }

    private function availableTable(string $token): DiningTable
    {
        $table = $this->tableForToken($token);
        abort_unless($table->qr_enabled, 404);
        $serviceMode = BusinessProfile::query()->first()?->service_mode ?? 'both';
        abort_if($serviceMode === 'takeaway', 404);

        return $table;
    }

    private function existingOrder(Order $order, DiningTable $table): JsonResponse
    {
        if ($order->dining_table_id !== $table->id || $order->source !== 'customer_qr') {
            throw ValidationException::withMessages(['order_key' => 'Use a new order key for this table.']);
        }

        return response()->json(['data' => $this->summary($order)]);
    }

    /** @return array{id: int, status: string, total: string, currency: string} */
    private function summary(Order $order): array
    {
        return [
            'id' => $order->id,
            'status' => $order->status,
            'total' => $order->total,
            'currency' => $order->currency,
        ];
    }
}
