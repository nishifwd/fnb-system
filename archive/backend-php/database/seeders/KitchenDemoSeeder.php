<?php

namespace Database\Seeders;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\FloorArea;
use App\Models\MenuCategory;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\TableVisit;
use App\Models\User;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\DB;

class KitchenDemoSeeder extends Seeder
{
    public function run(): void
    {
        DB::transaction(function (): void {
            $area = FloorArea::query()->firstOrCreate(['name' => 'Indoor'], [
                'sort_order' => 0,
                'position_x' => 0,
                'position_y' => 0,
                'width' => 100,
                'height' => 100,
            ]);
            $table = DiningTable::query()->firstOrCreate(['label' => 'DEMO'], [
                'floor_area_id' => $area->id,
                'capacity' => 4,
                'shape' => 'square',
                'rotation' => 0,
                'position_x' => 30,
                'position_y' => 70,
            ]);
            $note = 'Demo order: food and drinks from the same table';
            if (Order::query()->where('dining_table_id', $table->id)->where('note', $note)
                ->where('status', '!=', Order::SERVED)->exists()) {
                $this->command?->info('The open DEMO table order already exists.');

                return;
            }

            $drinks = MenuCategory::query()->firstOrCreate(['name' => 'Demo Drinks'], ['sort_order' => 90, 'is_active' => true]);
            $food = MenuCategory::query()->firstOrCreate(['name' => 'Demo Food'], ['sort_order' => 91, 'is_active' => true]);
            $lines = [
                ['category' => $drinks, 'name' => 'Sirap Bandung', 'price' => '6.00', 'quantity' => 2, 'is_drink' => true,
                    'preparation' => ['size' => 'large', 'temperature' => 'iced', 'sugar' => 'less', 'ice' => 'less']],
                ['category' => $drinks, 'name' => 'Teh Ais', 'price' => '5.00', 'quantity' => 1, 'is_drink' => true,
                    'preparation' => ['size' => 'standard', 'temperature' => 'iced', 'sugar' => 'standard', 'ice' => 'normal']],
                ['category' => $drinks, 'name' => 'Limau Ais', 'price' => '5.00', 'quantity' => 1, 'is_drink' => true,
                    'preparation' => ['size' => 'standard', 'temperature' => 'iced', 'sugar' => 'less', 'ice' => 'normal']],
                ['category' => $food, 'name' => 'Nasi Lemak', 'price' => '13.00', 'quantity' => 1, 'is_drink' => false,
                    'remark' => 'Without sambal'],
                ['category' => $food, 'name' => 'Mee Goreng', 'price' => '12.00', 'quantity' => 1, 'is_drink' => false,
                    'remark' => 'Less spicy'],
            ];

            $orderLines = [];
            $totalCents = 0;
            foreach ($lines as $line) {
                $item = MenuItem::query()->firstOrCreate(
                    ['menu_category_id' => $line['category']->id, 'name' => $line['name']],
                    [
                        'description' => 'Kitchen board demo item',
                        'price' => $line['price'],
                        'is_available' => true,
                        'is_drink' => $line['is_drink'],
                        'drink_options' => $line['is_drink'] ? [
                            'temperature' => true, 'sugar' => true, 'ice' => true, 'sizes' => ['standard', 'large'],
                        ] : null,
                        'sort_order' => 0,
                    ],
                );
                $lineCents = (int) round((float) $item->price * 100) * $line['quantity'];
                $totalCents += $lineCents;
                $orderLines[] = [
                    'menu_item_id' => $item->id,
                    'name' => $item->name,
                    'unit_price' => $item->price,
                    'quantity' => $line['quantity'],
                    'line_total' => number_format($lineCents / 100, 2, '.', ''),
                    'is_drink' => $line['is_drink'],
                    'status' => Order::PLACED,
                    'preparation' => $line['preparation'] ?? null,
                    'remark' => $line['remark'] ?? null,
                ];
            }

            $visit = TableVisit::openFor($table);
            $order = Order::query()->create([
                'dining_table_id' => $table->id,
                'table_visit_id' => $visit->id,
                'created_by' => User::query()->first()?->id,
                'order_type' => Order::DINE_IN,
                'source' => 'staff',
                'status' => Order::PLACED,
                'currency' => BusinessProfile::query()->first()?->currency ?? 'MYR',
                'total' => number_format($totalCents / 100, 2, '.', ''),
                'note' => $note,
            ]);
            $order->items()->createMany($orderLines);
            $this->command?->info("Created DEMO table order #{$order->id} with 3 drink lines and 2 food lines.");
        });
    }
}
