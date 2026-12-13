<?php

namespace Tests\Feature;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\TableVisit;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Str;
use Tests\TestCase;

class CustomerTableOrderTest extends TestCase
{
    use RefreshDatabase;

    public function test_guest_order_uses_table_token_and_reaches_kitchen_once(): void
    {
        BusinessProfile::factory()->create(['name' => 'Kopi Corner', 'currency' => 'MYR']);
        $table = DiningTable::factory()->create(['label' => 'T7']);
        $otherTable = DiningTable::factory()->create();
        TableVisit::openFor($table);
        $drink = MenuItem::factory()->create([
            'name' => 'Latte', 'price' => '12.00', 'is_drink' => true,
            'drink_options' => ['temperature' => true, 'sugar' => true, 'ice' => true, 'sizes' => ['standard', 'large']],
        ]);
        $food = MenuItem::factory()->create(['name' => 'Toast', 'price' => '8.00']);
        $base = '/api/v1/customer/tables/'.$table->qr_token;
        $key = (string) Str::uuid();

        $this->getJson($base.'/catalog')->assertOk()
            ->assertJsonPath('data.business_name', 'Kopi Corner')
            ->assertJsonPath('data.table.label', 'T7')
            ->assertJsonCount(2, 'data.menu');

        $payload = [
            'order_key' => $key,
            'expected_total' => '28.00',
            'dining_table_id' => $otherTable->id,
            'note' => 'Please bring napkins',
            'items' => [
                ['menu_item_id' => $drink->id, 'quantity' => 1, 'temperature' => 'iced', 'sugar' => 'less', 'ice' => 'normal', 'size' => 'large'],
                ['menu_item_id' => $food->id, 'quantity' => 2, 'remark' => 'No butter'],
            ],
        ];
        $order = $this->postJson($base.'/orders', $payload)->assertCreated()
            ->assertJsonPath('data.total', '28.00')->json('data');
        $this->postJson($base.'/orders', $payload)->assertOk()->assertJsonPath('data.id', $order['id']);
        $this->assertDatabaseCount('orders', 1);
        $this->assertDatabaseHas('orders', [
            'id' => $order['id'], 'dining_table_id' => $table->id, 'created_by' => null,
            'source' => 'customer_qr', 'public_order_key' => $key,
        ]);
        $this->getJson($base.'/orders/'.$key)->assertOk()->assertJsonPath('data.status', Order::PLACED);
        $this->getJson('/api/v1/customer/tables/'.$otherTable->qr_token.'/orders/'.$key)->assertNotFound();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_KITCHEN]))
            ->getJson('/api/v1/orders')->assertOk()
            ->assertJsonPath('data.0.source', 'customer_qr')
            ->assertJsonPath('data.0.items.0.preparation.size', 'large')
            ->assertJsonPath('data.0.items.1.remark', 'No butter');
    }

    public function test_qr_access_can_be_disabled_and_rotated_by_manager(): void
    {
        $table = DiningTable::factory()->create();
        $oldToken = $table->qr_token;
        $this->getJson('/api/v1/customer/tables/invalid/catalog')->assertNotFound();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]))
            ->postJson('/api/v1/tables/'.$table->id.'/qr/rotate')->assertForbidden();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));
        $this->patchJson('/api/v1/tables/'.$table->id.'/qr', ['qr_enabled' => false])
            ->assertOk()->assertJsonPath('data.qr_enabled', false);
        $this->getJson('/api/v1/customer/tables/'.$oldToken.'/catalog')->assertNotFound();

        $this->patchJson('/api/v1/tables/'.$table->id.'/qr', ['qr_enabled' => true])->assertOk();
        $newToken = $this->postJson('/api/v1/tables/'.$table->id.'/qr/rotate')->assertOk()->json('data.qr_token');
        $this->assertNotSame($oldToken, $newToken);
        $this->getJson('/api/v1/customer/tables/'.$oldToken.'/catalog')->assertNotFound();
        $this->getJson('/api/v1/customer/tables/'.$newToken.'/catalog')->assertOk();
    }

    public function test_customer_order_respects_service_mode_and_menu_validation(): void
    {
        $business = BusinessProfile::factory()->create(['service_mode' => 'both']);
        $table = DiningTable::factory()->create();
        TableVisit::openFor($table);
        $food = MenuItem::factory()->create();
        $base = '/api/v1/customer/tables/'.$table->qr_token;
        $key = (string) Str::uuid();

        $this->postJson($base.'/orders', [
            'order_key' => $key,
            'expected_total' => $food->price,
            'dining_table_id' => 999,
            'items' => [['menu_item_id' => $food->id, 'quantity' => 1, 'temperature' => 'hot']],
        ])->assertUnprocessable()->assertJsonValidationErrors('items.0');
        $food->update(['is_available' => false]);
        $this->postJson($base.'/orders', [
            'order_key' => $key,
            'expected_total' => $food->price,
            'items' => [['menu_item_id' => $food->id, 'quantity' => 1]],
        ])->assertUnprocessable()->assertJsonValidationErrors('items');
        $this->assertDatabaseCount('orders', 0);

        $business->update(['service_mode' => 'takeaway']);
        $this->getJson($base.'/catalog')->assertNotFound();
        $this->postJson($base.'/orders', [
            'order_key' => $key,
            'expected_total' => $food->price,
            'items' => [['menu_item_id' => $food->id, 'quantity' => 1]],
        ])->assertNotFound();
    }

    public function test_customer_must_confirm_updated_menu_subtotal(): void
    {
        $table = DiningTable::factory()->create();
        $food = MenuItem::factory()->create(['price' => '8.00']);
        TableVisit::openFor($table);
        $base = '/api/v1/customer/tables/'.$table->qr_token.'/orders';
        $payload = [
            'order_key' => (string) Str::uuid(),
            'expected_total' => '8.00',
            'items' => [['menu_item_id' => $food->id, 'quantity' => 1]],
        ];

        $food->update(['price' => '9.00']);
        $this->postJson($base, $payload)->assertUnprocessable()->assertJsonValidationErrors('expected_total');
        $this->assertDatabaseCount('orders', 0);
        $this->postJson($base, [...$payload, 'expected_total' => '9.00'])
            ->assertCreated()->assertJsonPath('data.total', '9.00');
    }

    public function test_catalog_reads_do_not_use_order_submission_limit(): void
    {
        $table = DiningTable::factory()->create();
        $food = MenuItem::factory()->create(['price' => '8.00']);
        TableVisit::openFor($table);
        $base = '/api/v1/customer/tables/'.$table->qr_token;

        for ($attempt = 0; $attempt < 10; $attempt++) {
            $this->getJson($base.'/catalog')->assertOk();
        }

        $this->postJson($base.'/orders', [
            'order_key' => (string) Str::uuid(),
            'expected_total' => '8.00',
            'items' => [['menu_item_id' => $food->id, 'quantity' => 1]],
        ])->assertCreated();
    }
}
