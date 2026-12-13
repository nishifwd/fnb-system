<?php

namespace Tests\Feature;

use App\Models\DiningTable;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\TableVisit;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Str;
use Tests\TestCase;

class TableVisitTest extends TestCase
{
    use RefreshDatabase;

    public function test_friends_order_separately_and_same_qr_opens_for_next_seating(): void
    {
        $table = DiningTable::factory()->create();
        $item = MenuItem::factory()->create(['price' => '10.00']);
        $staff = User::factory()->create(['role' => User::ROLE_WAITER]);
        $base = '/api/v1/customer/tables/'.$table->qr_token;
        $this->postJson($base.'/orders', $this->orderPayload($item->id))->assertUnprocessable()->assertJsonValidationErrors('table');

        $this->actingAs($staff);
        $firstVisit = $this->postJson('/api/v1/tables/'.$table->id.'/visit')->assertOk()->json('data');
        $this->postJson('/api/v1/tables/'.$table->id.'/visit')->assertOk()->assertJsonPath('data.id', $firstVisit['id']);
        $first = $this->customerOrder($base, $item->id);
        $second = $this->customerOrder($base, $item->id);
        $this->assertNotSame($first, $second);
        $this->assertDatabaseHas('orders', ['id' => $first, 'table_visit_id' => $firstVisit['id']]);
        $this->assertDatabaseHas('orders', ['id' => $second, 'table_visit_id' => $firstVisit['id']]);
        $this->deleteJson('/api/v1/tables/'.$table->id.'/visit')->assertStatus(409);

        foreach ([$first, $second] as $id) {
            $bill = $this->getJson('/api/v1/billing/orders/'.$id)->assertOk()->json('data.bill');
            $this->postJson('/api/v1/billing/orders/'.$id.'/payment', [
                'payment_method' => 'cash', 'discount_amount' => '0', 'expected_grand_total' => $bill['grand_total'],
            ])->assertOk();
        }
        $this->assertNotNull($table->fresh()->active_visit_id);
        $kitchen = User::factory()->create(['role' => User::ROLE_KITCHEN]);
        foreach ([$first, $second] as $id) {
            $this->actingAs($kitchen);
            $this->patchJson('/api/v1/orders/'.$id.'/status', ['status' => Order::PREPARING])->assertOk();
            $this->patchJson('/api/v1/orders/'.$id.'/status', ['status' => Order::READY])->assertOk();
            $this->actingAs($staff);
            $this->patchJson('/api/v1/orders/'.$id.'/status', ['status' => Order::SERVED])->assertOk();
        }
        $this->assertNull($table->fresh()->active_visit_id);
        $this->assertNotNull(TableVisit::findOrFail($firstVisit['id'])->closed_at);
        $this->postJson($base.'/orders', $this->orderPayload($item->id))->assertUnprocessable()->assertJsonValidationErrors('table');

        $nextVisit = $this->postJson('/api/v1/tables/'.$table->id.'/visit')->assertOk()->json('data');
        $this->assertNotSame($firstVisit['id'], $nextVisit['id']);
        $this->customerOrder($base, $item->id);
    }

    public function test_unpaid_orders_can_be_combined_in_one_verified_table_payment(): void
    {
        $table = DiningTable::factory()->create();
        $item = MenuItem::factory()->create(['price' => '10.00']);
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]));
        $visit = $this->postJson('/api/v1/tables/'.$table->id.'/visit')->assertOk()->json('data');
        $base = '/api/v1/customer/tables/'.$table->qr_token;
        $first = $this->customerOrder($base, $item->id);
        $second = $this->customerOrder($base, $item->id);

        $bill = $this->getJson('/api/v1/table-visits/'.$visit['id'].'/bill?discount_amount=2')->assertOk()
            ->assertJsonPath('data.subtotal', '20.00')->assertJsonPath('data.discount_amount', '2.00')
            ->assertJsonCount(2, 'data.orders')->json('data');
        $payment = ['payment_method' => 'card', 'discount_amount' => '2', 'expected_grand_total' => $bill['grand_total']];
        $this->postJson('/api/v1/table-visits/'.$visit['id'].'/payment', $payment)->assertUnprocessable()->assertJsonValidationErrors('confirmed_payment');
        $this->postJson('/api/v1/table-visits/'.$visit['id'].'/payment', [...$payment, 'confirmed_payment' => true, 'expected_grand_total' => '0'])->assertStatus(409);
        $this->postJson('/api/v1/table-visits/'.$visit['id'].'/payment', [...$payment, 'confirmed_payment' => true, 'payment_reference' => 'terminal-42'])->assertOk()
            ->assertJsonPath('data.grand_total', $bill['grand_total']);
        foreach ([$first, $second] as $id) {
            $this->assertDatabaseHas('orders', ['id' => $id, 'payment_method' => 'card', 'payment_reference' => 'terminal-42']);
        }
        $this->assertSame('2.00', number_format((float) Order::whereIn('id', [$first, $second])->sum('discount_amount'), 2, '.', ''));
        $this->deleteJson('/api/v1/tables/'.$table->id.'/visit')->assertNoContent();
        $this->assertNull($table->fresh()->active_visit_id);
    }

    public function test_table_checkout_excludes_an_order_already_paid_separately(): void
    {
        $table = DiningTable::factory()->create();
        $item = MenuItem::factory()->create(['price' => '10.00']);
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]));
        $visit = $this->postJson('/api/v1/tables/'.$table->id.'/visit')->assertOk()->json('data');
        $base = '/api/v1/customer/tables/'.$table->qr_token;
        $first = $this->customerOrder($base, $item->id);
        $second = $this->customerOrder($base, $item->id);

        $this->postJson('/api/v1/billing/orders/'.$first.'/payment', [
            'payment_method' => 'cash', 'discount_amount' => '0', 'expected_grand_total' => '10.00',
        ])->assertOk();
        $this->getJson('/api/v1/table-visits/'.$visit['id'].'/bill')->assertOk()
            ->assertJsonPath('data.subtotal', '10.00')->assertJsonCount(1, 'data.orders')
            ->assertJsonPath('data.orders.0.order.id', $second);
        $this->deleteJson('/api/v1/tables/'.$table->id.'/visit')->assertStatus(409);
    }

    private function customerOrder(string $base, int $itemId): int
    {
        return $this->postJson($base.'/orders', $this->orderPayload($itemId))->assertCreated()->json('data.id');
    }

    /** @return array<string, mixed> */
    private function orderPayload(int $itemId): array
    {
        return [
            'order_key' => (string) Str::uuid(), 'expected_total' => '10.00',
            'items' => [['menu_item_id' => $itemId, 'quantity' => 1]],
        ];
    }
}
