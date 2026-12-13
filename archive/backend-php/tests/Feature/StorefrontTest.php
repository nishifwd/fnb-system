<?php

namespace Tests\Feature;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\MenuCategory;
use App\Models\MenuItem;
use App\Models\Order;
use Carbon\CarbonImmutable;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class StorefrontTest extends TestCase
{
    use RefreshDatabase;

    protected function setUp(): void
    {
        parent::setUp();

        BusinessProfile::factory()->create([
            'id' => 1,
            'name' => 'Kopi Corner',
            'phone' => '03-1111 2222',
            'address' => '12 Jalan Bunga',
            'service_mode' => 'both',
            'timezone' => 'Asia/Kuala_Lumpur',
            'opening_hours' => [
                'mon' => ['closed' => true, 'open' => null, 'close' => null],
                'tue' => ['closed' => false, 'open' => '10:00', 'close' => '22:00'],
                'wed' => ['closed' => false, 'open' => '10:00', 'close' => '22:00'],
                'thu' => ['closed' => false, 'open' => '10:00', 'close' => '22:00'],
                'fri' => ['closed' => false, 'open' => '10:00', 'close' => '23:00'],
                'sat' => ['closed' => false, 'open' => '09:00', 'close' => '23:00'],
                'sun' => ['closed' => false, 'open' => '09:00', 'close' => '23:00'],
            ],
            'halal_status' => 'muslim_friendly',
            'halal_note' => 'Chicken from halal suppliers.',
            'about' => 'A small kopitiam.',
        ]);
    }

    public function test_shows_the_store_profile_hours_and_open_status_without_logging_in(): void
    {
        // Wednesday 11 November 2026, 15:00 in Kuala Lumpur.
        $this->travelTo(CarbonImmutable::parse('2026-11-11 07:00:00', 'UTC'));

        $this->getJson('/api/v1/customer/store')->assertOk()
            ->assertJsonPath('data.name', 'Kopi Corner')
            ->assertJsonPath('data.about', 'A small kopitiam.')
            ->assertJsonPath('data.address', '12 Jalan Bunga')
            ->assertJsonPath('data.halal.label', 'Muslim-friendly')
            ->assertJsonPath('data.halal.note', 'Chicken from halal suppliers.')
            ->assertJsonPath('data.today', 'wed')
            ->assertJsonPath('data.local_time', '15:00')
            ->assertJsonPath('data.open_now', true)
            ->assertJsonPath('data.status_text', 'Open now · closes 22:00')
            ->assertJsonPath('data.hours.0', ['day' => 'mon', 'label' => 'Monday', 'open' => null, 'close' => null])
            ->assertJsonPath('data.hours.4.close', '23:00')
            ->assertJsonPath('data.bookings_enabled', true)
            ->assertJsonPath('data.logo_url', null);
    }

    public function test_tells_customers_when_a_closed_store_opens_next(): void
    {
        // Sunday 15 November 2026, 23:30 in Kuala Lumpur: Monday is closed, so the next opening is Tuesday.
        $this->travelTo(CarbonImmutable::parse('2026-11-15 15:30:00', 'UTC'));
        $this->getJson('/api/v1/customer/store')
            ->assertJsonPath('data.open_now', false)
            ->assertJsonPath('data.status_text', 'Closed · opens Tuesday 10:00');

        // Tuesday 17 November 2026, 08:00: opens later the same day.
        $this->travelTo(CarbonImmutable::parse('2026-11-17 00:00:00', 'UTC'));
        $this->getJson('/api/v1/customer/store')->assertJsonPath('data.status_text', 'Closed · opens today 10:00');

        // Saturday 14 November 2026, 23:30: Sunday opens tomorrow.
        $this->travelTo(CarbonImmutable::parse('2026-11-14 15:30:00', 'UTC'));
        $this->getJson('/api/v1/customer/store')->assertJsonPath('data.status_text', 'Closed · opens tomorrow 09:00');
    }

    public function test_lists_only_orderable_items_grouped_by_category_with_best_sellers(): void
    {
        $coffee = MenuCategory::factory()->create(['name' => 'Coffee', 'sort_order' => 0, 'is_active' => true]);
        $food = MenuCategory::factory()->create(['name' => 'Food', 'sort_order' => 1, 'is_active' => true]);
        $hidden = MenuCategory::factory()->create(['name' => 'Seasonal', 'sort_order' => 2, 'is_active' => false]);
        $empty = MenuCategory::factory()->create(['name' => 'Desserts', 'sort_order' => 3, 'is_active' => true]);
        MenuItem::factory()->create(['menu_category_id' => $coffee->id, 'name' => 'Flat White', 'price' => 12, 'is_available' => true, 'is_drink' => true]);
        MenuItem::factory()->create(['menu_category_id' => $food->id, 'name' => 'Nasi Lemak', 'price' => 15, 'is_available' => true]);
        MenuItem::factory()->create(['menu_category_id' => $food->id, 'name' => 'Sold Out Soup', 'is_available' => false]);
        MenuItem::factory()->create(['menu_category_id' => $hidden->id, 'name' => 'Pumpkin Latte', 'is_available' => true]);
        MenuItem::factory()->create(['menu_category_id' => $empty->id, 'name' => 'Old Cake', 'is_available' => false]);
        $order = Order::factory()->create(['dining_table_id' => DiningTable::factory()->create()->id, 'created_by' => null]);
        $order->items()->createMany([
            ['name' => 'Flat White', 'unit_price' => 12, 'quantity' => 2, 'line_total' => 24, 'is_drink' => true, 'status' => 'served'],
            ['name' => 'Nasi Lemak', 'unit_price' => 15, 'quantity' => 4, 'line_total' => 60, 'is_drink' => false, 'status' => 'served'],
            ['name' => 'Sold Out Soup', 'unit_price' => 9, 'quantity' => 9, 'line_total' => 81, 'is_drink' => false, 'status' => 'served'],
        ]);

        $response = $this->getJson('/api/v1/customer/store')->assertOk()
            ->assertJsonPath('data.best_sellers', ['Nasi Lemak', 'Flat White'])
            ->assertJsonCount(2, 'data.menu')
            ->assertJsonPath('data.menu.0.name', 'Coffee')
            ->assertJsonPath('data.menu.0.items.0.name', 'Flat White')
            ->assertJsonPath('data.menu.0.items.0.price', '12.00')
            ->assertJsonPath('data.menu.0.items.0.is_drink', true)
            ->assertJsonPath('data.menu.1.name', 'Food')
            ->assertJsonCount(1, 'data.menu.1.items');

        $this->assertStringNotContainsString('Pumpkin Latte', $response->getContent());
    }

    public function test_logo_is_public_only_when_one_was_uploaded(): void
    {
        $this->get('/api/v1/customer/store/logo')->assertNotFound();
    }
}
