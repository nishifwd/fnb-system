<?php

namespace Tests\Feature;

use App\Models\ChatConversation;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class ChatbotSettingsTest extends TestCase
{
    use RefreshDatabase;

    /** @return array<string, mixed> */
    private function business(array $overrides = []): array
    {
        return array_merge([
            'name' => 'Kopi Corner',
            'currency' => 'MYR',
            'service_mode' => 'both',
        ], $overrides);
    }

    public function test_owner_saves_opening_hours_halal_status_and_about(): void
    {
        $this->actingAs(User::factory()->create(['role' => User::ROLE_OWNER]));

        $this->putJson('/api/v1/business', $this->business([
            'timezone' => 'Asia/Kuala_Lumpur',
            'opening_hours' => [
                'mon' => ['closed' => true],
                'tue' => ['closed' => false, 'open' => '08:00', 'close' => '17:30'],
            ],
            'halal_status' => 'certified',
            'halal_note' => 'JAKIM certificate on display.',
            'about' => 'A small kopitiam.',
        ]))->assertCreated()
            ->assertJsonPath('data.halal_status', 'certified')
            ->assertJsonPath('data.opening_hours.tue.open', '08:00')
            ->assertJsonPath('data.opening_hours.mon.closed', true)
            ->assertJsonPath('data.opening_hours.sun.closed', true)
            ->assertJsonPath('data.about', 'A small kopitiam.');

        $this->putJson('/api/v1/business', $this->business([
            'opening_hours' => ['tue' => ['closed' => false, 'open' => '18:00', 'close' => '09:00']],
        ]))->assertUnprocessable()->assertJsonValidationErrors('opening_hours.tue');
        $this->putJson('/api/v1/business', $this->business([
            'opening_hours' => ['funday' => ['closed' => true]],
            'halal_status' => 'maybe',
            'timezone' => 'Mars/Base',
        ]))->assertUnprocessable()->assertJsonValidationErrors(['opening_hours', 'halal_status', 'timezone']);

        // Saving without the new fields keeps them.
        $this->putJson('/api/v1/business', $this->business())->assertOk()
            ->assertJsonPath('data.halal_status', 'certified');
    }

    public function test_managers_manage_faqs_and_see_unanswered_questions(): void
    {
        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));

        $faq = $this->postJson('/api/v1/faqs', ['question' => 'Wifi?', 'answer' => 'Yes, free.', 'is_active' => true])
            ->assertCreated()->assertJsonPath('data.sort_order', 0)->json('data');
        $this->postJson('/api/v1/faqs', ['question' => 'Parking?', 'answer' => 'Street parking.', 'is_active' => false])
            ->assertCreated()->assertJsonPath('data.sort_order', 1);
        $this->putJson("/api/v1/faqs/{$faq['id']}", ['question' => 'Do you have wifi?', 'answer' => 'Yes.', 'is_active' => true])
            ->assertOk()->assertJsonPath('data.question', 'Do you have wifi?');
        $this->postJson('/api/v1/faqs', ['question' => '', 'answer' => '', 'is_active' => true])
            ->assertUnprocessable()->assertJsonValidationErrors(['question', 'answer']);
        $this->getJson('/api/v1/faqs')->assertOk()->assertJsonCount(2, 'data');
        $this->deleteJson("/api/v1/faqs/{$faq['id']}")->assertNoContent();

        $conversation = ChatConversation::query()->create(['public_id' => fake()->uuid()]);
        $conversation->messages()->create(['role' => 'user', 'content' => 'Do you sell durian cake?', 'low_confidence' => true]);
        $conversation->messages()->create(['role' => 'user', 'content' => 'What time do you open?']);
        $this->getJson('/api/v1/faqs/unanswered')->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.question', 'Do you sell durian cake?');

        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]));
        $this->getJson('/api/v1/faqs')->assertForbidden();
    }
}
