<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\OrderResource;
use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\FloorArea;
use App\Models\FloorLayout;
use App\Models\MenuItem;
use App\Models\Order;
use App\OrderPlacement;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

class OrderController extends Controller
{
    public function catalog(): JsonResponse
    {
        $business = BusinessProfile::query()->first();
        $tables = DiningTable::query()->with(['area', 'activeVisit'])->orderBy('label')->get()->map(fn (DiningTable $table): array => [
            'id' => $table->id,
            'label' => $table->label,
            'area' => $table->area?->name ?? 'Unassigned',
            'floor_area_id' => $table->floor_area_id,
            'shape' => $table->shape,
            'capacity' => $table->capacity,
            'rotation' => $table->rotation,
            'position_x' => $table->position_x,
            'position_y' => $table->position_y,
            'visit' => $table->activeVisit ? [
                'id' => $table->activeVisit->id,
            ] : null,
        ]);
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
            'tables' => $tables,
            'areas' => FloorArea::query()->orderBy('sort_order')->get(['id', 'name', 'sort_order', 'position_x', 'position_y', 'width', 'height']),
            'layout' => FloorLayout::query()->firstOrCreate(['id' => 1])->only(['entrance_x', 'entrance_y']),
            'menu' => $menu,
            'currency' => $business?->currency ?? 'MYR',
            'service_mode' => $business?->service_mode ?? 'both',
        ]]);
    }

    public function index(): AnonymousResourceCollection
    {
        return OrderResource::collection(
            Order::query()->with(['table', 'items'])->where('status', '!=', Order::SERVED)
                ->latest()->limit(100)->get(),
        );
    }

    public function store(Request $request, OrderPlacement $placement): OrderResource
    {
        Gate::authorize('place-orders');

        $data = $request->validate(array_merge([
            'order_type' => ['required', Rule::in([Order::DINE_IN, Order::TAKEAWAY])],
            'dining_table_id' => ['required_if:order_type,dine_in', 'prohibited_if:order_type,takeaway', 'integer', 'exists:dining_tables,id'],
            'pickup_name' => ['nullable', 'string', 'max:100', 'prohibited_if:order_type,dine_in'],
            'note' => ['nullable', 'string', 'max:1000'],
        ], OrderPlacement::itemRules()));

        $order = $placement->create($data, $request->user());

        return new OrderResource($order->load(['table', 'items']));
    }

    public function updateStatus(Request $request, Order $order): OrderResource|JsonResponse
    {
        $data = $request->validate(['status' => ['required', Rule::in([Order::PREPARING, Order::READY, Order::SERVED])]]);
        $expected = match ($data['status']) {
            Order::PREPARING => Order::PLACED,
            Order::READY => Order::PREPARING,
            Order::SERVED => Order::READY,
        };

        Gate::authorize($data['status'] === Order::SERVED ? 'place-orders' : 'work-kitchen');

        $updated = DB::transaction(function () use ($order, $expected, $data): int {
            $updated = Order::query()->whereKey($order->id)->where('status', $expected)
                ->update(['status' => $data['status']]);
            if ($updated > 0 && $data['status'] !== Order::SERVED) {
                $order->items()->update(['status' => $data['status']]);
            }

            return $updated;
        });
        if ($updated === 0) {
            return response()->json(['message' => 'The order status has changed. Refresh and try again.'], 409);
        }

        if ($data['status'] === Order::SERVED && $order->table_visit_id) {
            $order->tableVisit->closeIfSettled();
        }

        return new OrderResource($order->fresh()->load(['table', 'items']));
    }

    public function updateStationStatus(Request $request, Order $order, string $station): OrderResource|JsonResponse
    {
        Gate::authorize('work-kitchen');
        abort_unless(in_array($station, ['food', 'drinks'], true), 404);
        $data = $request->validate(['status' => ['required', Rule::in([Order::PREPARING, Order::READY])]]);
        $expected = $data['status'] === Order::PREPARING ? Order::PLACED : Order::PREPARING;

        $updated = DB::transaction(function () use ($order, $station, $expected, $data): bool {
            $lockedOrder = Order::query()->whereKey($order->id)->lockForUpdate()->firstOrFail();
            if ($lockedOrder->status === Order::SERVED) {
                return false;
            }

            $stationItems = $lockedOrder->items()->where('is_drink', $station === 'drinks');
            $statuses = $stationItems->pluck('status');
            if ($statuses->isEmpty() || $statuses->contains(fn (string $status): bool => $status !== $expected)) {
                return false;
            }

            $stationItems->update(['status' => $data['status']]);
            $allStatuses = $lockedOrder->items()->pluck('status');
            $orderStatus = $allStatuses->every(fn (string $status): bool => $status === Order::READY)
                ? Order::READY
                : ($allStatuses->every(fn (string $status): bool => $status === Order::PLACED) ? Order::PLACED : Order::PREPARING);
            $lockedOrder->update(['status' => $orderStatus]);

            return true;
        });

        if (! $updated) {
            return response()->json(['message' => 'This station has changed. Refresh and try again.'], 409);
        }

        return new OrderResource($order->fresh()->load(['table', 'items']));
    }
}
