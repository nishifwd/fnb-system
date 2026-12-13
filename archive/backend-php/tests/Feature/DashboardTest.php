<?php

namespace Tests\Feature;

use App\Models\BusinessProfile;
use App\Models\Order;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class DashboardTest extends TestCase
{
    use RefreshDatabase;

    public function test_dashboard_counts_recorded_payments_by_currency_and_payment_date(): void
    {
        BusinessProfile::factory()->create(['currency' => 'MYR']);
        Order::factory()->create(['currency' => 'MYR', 'grand_total' => '12.30', 'payment_method' => 'cash', 'paid_at' => now()->subDay()]);
        Order::factory()->create(['currency' => 'MYR', 'grand_total' => '8.20', 'payment_method' => 'card', 'paid_at' => now()->subDays(10)]);
        Order::factory()->create(['currency' => 'MYR', 'grand_total' => '5.00', 'payment_method' => 'qr', 'paid_at' => now()->subDays(40)]);
        Order::factory()->create(['currency' => 'MYR', 'receipt_currency' => 'USD', 'grand_total' => '9.00', 'payment_method' => 'cash', 'paid_at' => now()]);
        Order::factory()->create(['currency' => 'MYR', 'total' => '100.00', 'grand_total' => null, 'paid_at' => null]);

        $this->getJson('/api/v1/dashboard')->assertUnauthorized();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]))
            ->getJson('/api/v1/dashboard')->assertForbidden();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]))
            ->getJson('/api/v1/dashboard')->assertOk()
            ->assertJsonCount(2, 'data.currencies')
            ->assertJsonPath('data.currencies.0.currency', 'MYR')
            ->assertJsonPath('data.currencies.0.total', '25.50')
            ->assertJsonPath('data.currencies.0.last_7_days', '12.30')
            ->assertJsonPath('data.currencies.0.last_30_days', '20.50')
            ->assertJsonPath('data.currencies.0.paid_orders', 3)
            ->assertJsonPath('data.currencies.1.currency', 'USD')
            ->assertJsonPath('data.currencies.1.total', '9.00')
            ->assertJsonPath('data.currencies.1.paid_orders', 1)
            ->assertJsonFragment(['method' => 'card', 'total' => '8.20', 'orders' => 1]);
    }

    public function test_dashboard_shows_zero_in_business_currency_before_first_payment(): void
    {
        BusinessProfile::factory()->create(['currency' => 'USD']);

        $this->actingAs(User::factory()->create(['role' => User::ROLE_OWNER]))
            ->getJson('/api/v1/dashboard')->assertOk()
            ->assertJsonPath('data.currencies.0.currency', 'USD')
            ->assertJsonPath('data.currencies.0.total', '0.00')
            ->assertJsonPath('data.currencies.0.paid_orders', 0);
    }
}
