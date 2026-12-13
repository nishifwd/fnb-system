<?php

namespace Tests\Feature;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\Reservation;
use App\Models\User;
use Carbon\CarbonImmutable;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class ReservationTest extends TestCase
{
    use RefreshDatabase;

    protected function setUp(): void
    {
        parent::setUp();

        // Wednesday 11 November 2026, 10:00 in Kuala Lumpur.
        $this->travelTo(CarbonImmutable::parse('2026-11-11 02:00:00', 'UTC'));
        $open = ['closed' => false, 'open' => '10:00', 'close' => '22:00'];
        BusinessProfile::factory()->create([
            'id' => 1,
            'opening_hours' => [
                'mon' => ['closed' => true, 'open' => null, 'close' => null],
                'tue' => $open, 'wed' => $open, 'thu' => $open, 'fri' => $open, 'sat' => $open, 'sun' => $open,
            ],
        ]);
        DiningTable::factory()->create(['label' => 'A', 'capacity' => 2]);
        DiningTable::factory()->create(['label' => 'B', 'capacity' => 4]);
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]));
    }

    /** @return array<string, mixed> */
    private function booking(array $overrides = []): array
    {
        return array_merge([
            'customer_name' => 'Aisyah',
            'phone' => '012-345 6789',
            'party_size' => 2,
            'date' => '2026-11-12',
            'time' => '19:00',
        ], $overrides);
    }

    public function test_bookings_fill_the_smallest_free_table_until_the_slot_is_full(): void
    {
        $first = $this->postJson('/api/v1/reservations', $this->booking())
            ->assertCreated()
            ->assertJsonPath('data.table_label', 'A')
            ->assertJsonPath('data.time', '19:00')
            ->assertJsonPath('data.source', 'staff')
            ->json('data');
        $this->assertMatchesRegularExpression('/^[A-Z0-9]{6}$/', $first['reference']);
        $this->assertSame('2026-11-12 11:00:00', Reservation::query()->find($first['id'])->starts_at->format('Y-m-d H:i:s'));

        $this->postJson('/api/v1/reservations', $this->booking(['time' => '20:00']))
            ->assertCreated()->assertJsonPath('data.table_label', 'B');
        $this->postJson('/api/v1/reservations', $this->booking(['time' => '19:30']))
            ->assertUnprocessable()->assertJsonValidationErrors('time');

        // Outside the 90 minute window, table A is free again.
        $this->postJson('/api/v1/reservations', $this->booking(['time' => '20:30', 'party_size' => 1]))
            ->assertCreated()->assertJsonPath('data.table_label', 'A');

        $this->getJson('/api/v1/reservations?date=2026-11-12')->assertOk()
            ->assertJsonPath('data.date', '2026-11-12')
            ->assertJsonCount(3, 'data.reservations')
            ->assertJsonPath('data.reservations.0.time', '19:00');
    }

    public function test_bookings_follow_opening_hours_and_limits(): void
    {
        $this->postJson('/api/v1/reservations', $this->booking(['date' => '2026-11-16']))
            ->assertUnprocessable()->assertJsonPath('errors.date.0', 'The restaurant is closed on Monday, 16 November.');
        $this->postJson('/api/v1/reservations', $this->booking(['time' => '09:30']))
            ->assertUnprocessable()->assertJsonPath('errors.time.0', 'On Thursday, bookings must start between 10:00 and 20:30.');
        $this->postJson('/api/v1/reservations', $this->booking(['time' => '21:00']))
            ->assertUnprocessable()->assertJsonValidationErrors('time');
        $this->postJson('/api/v1/reservations', $this->booking(['date' => '2026-11-11', 'time' => '09:00']))
            ->assertUnprocessable()->assertJsonValidationErrors('time');
        $this->postJson('/api/v1/reservations', $this->booking(['date' => '2026-12-31']))
            ->assertUnprocessable()->assertJsonValidationErrors('date');
        $this->postJson('/api/v1/reservations', $this->booking(['party_size' => 5]))
            ->assertUnprocessable()->assertJsonValidationErrors('party_size');
        $this->postJson('/api/v1/reservations', $this->booking(['date' => '2026-02-30']))
            ->assertUnprocessable()->assertJsonValidationErrors('date');
        $this->postJson('/api/v1/reservations', $this->booking(['phone' => 'call me']))
            ->assertUnprocessable()->assertJsonValidationErrors('phone');

        BusinessProfile::query()->find(1)->update(['service_mode' => 'takeaway']);
        $this->postJson('/api/v1/reservations', $this->booking())
            ->assertUnprocessable()->assertJsonValidationErrors('date');
        $this->assertSame(0, Reservation::query()->count());
    }

    public function test_staff_update_booking_status_and_kitchen_cannot_see_bookings(): void
    {
        $booking = $this->postJson('/api/v1/reservations', $this->booking())->assertCreated()->json('data');

        $this->patchJson("/api/v1/reservations/{$booking['id']}/status", ['status' => 'seated'])
            ->assertOk()->assertJsonPath('data.status', 'seated');
        $this->patchJson("/api/v1/reservations/{$booking['id']}/status", ['status' => 'cancelled'])
            ->assertStatus(409);
        $this->patchJson("/api/v1/reservations/{$booking['id']}/status", ['status' => 'confirmed'])
            ->assertUnprocessable();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_KITCHEN]));
        $this->getJson('/api/v1/reservations')->assertForbidden();
    }
}
