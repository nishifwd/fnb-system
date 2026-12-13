<?php

namespace Tests\Feature;

use App\Chat\KnowledgeIndexer;
use App\Chat\KnowledgeSearch;
use App\Models\BusinessProfile;
use App\Models\ChatMessage;
use App\Models\DiningTable;
use App\Models\FaqEntry;
use App\Models\KnowledgeChunk;
use App\Models\MenuCategory;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\Reservation;
use Carbon\CarbonImmutable;
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\RateLimiter;
use Tests\TestCase;

class CustomerChatTest extends TestCase
{
    use RefreshDatabase;

    protected function setUp(): void
    {
        parent::setUp();

        config(['services.ollama.chat_model' => 'qwen3:8b', 'services.ollama.think' => false, 'services.ollama.min_similarity' => 0.5]);
        // Wednesday 11 November 2026, 10:00 in Kuala Lumpur.
        $this->travelTo(CarbonImmutable::parse('2026-11-11 02:00:00', 'UTC'));
        $open = ['closed' => false, 'open' => '09:00', 'close' => '22:00'];
        BusinessProfile::factory()->create([
            'id' => 1,
            'name' => 'Kopi Corner',
            'phone' => '03-1111 2222',
            'opening_hours' => array_fill_keys(BusinessProfile::DAYS, $open),
            'halal_status' => 'muslim_friendly',
        ]);
        DiningTable::factory()->create(['label' => 'T1', 'capacity' => 4]);
        FaqEntry::query()->create(['question' => 'Do you have wifi?', 'answer' => 'Yes, the password is on the counter.', 'is_active' => true]);
    }

    /**
     * @param  list<array<string, mixed>>  $chatResponses
     */
    private function fakeOllama(array $chatResponses): void
    {
        $sequence = Http::sequence();
        foreach ($chatResponses as $message) {
            $sequence->push(['message' => ['role' => 'assistant', 'content' => '', ...$message]]);
        }
        Http::fake([
            '*/api/embed' => fn (Request $request) => Http::response([
                'embeddings' => array_map(
                    fn (string $text): array => str_contains(strtolower($text), 'wifi') ? [1.0, 0.0] : [0.0, 1.0],
                    $request['input'],
                ),
            ]),
            '*/api/chat' => $sequence,
        ]);
    }

    /** @return array<string, mixed> */
    private function toolCall(string $name, array $arguments): array
    {
        return ['tool_calls' => [['function' => ['name' => $name, 'arguments' => $arguments]]]];
    }

    public function test_answers_with_business_facts_and_retrieved_knowledge(): void
    {
        $this->fakeOllama([['content' => '<think>hmm</think>Yes, we have free wifi.'], ['content' => "Okay, the user says thanks.\n</think>\n\nYou are welcome!"]]);

        $response = $this->postJson('/api/v1/customer/chat', ['message' => 'Is there wifi here?'])
            ->assertOk()
            ->assertJsonPath('data.reply', 'Yes, we have free wifi.')
            ->assertJsonPath('data.offline', false)
            ->assertJsonPath('data.booking', null);

        Http::assertSent(function (Request $request): bool {
            if (! str_ends_with($request->url(), '/api/chat')) {
                return false;
            }
            $system = $request['messages'][0]['content'];

            return $request['model'] === 'qwen3:8b'
                && $request['think'] === false
                && str_contains($system, 'Kopi Corner')
                && str_contains($system, 'Muslim-friendly')
                && str_contains($system, 'Wednesday, 11 November 2026, 10:00')
                && str_contains($system, 'The restaurant is open right now')
                && str_contains($system, "KNOWLEDGE (most relevant first)\n- Question: Do you have wifi?")
                && $request['messages'][1] === ['role' => 'user', 'content' => 'Is there wifi here?'];
        });
        $this->assertSame(1, KnowledgeChunk::query()->whereNotNull('embedding')->where('source_key', 'like', 'faq:%')->count());

        // The next message continues the same conversation with history.
        $this->postJson('/api/v1/customer/chat', ['conversation_id' => $response->json('data.conversation_id'), 'message' => 'Thanks'])
            ->assertOk()->assertJsonPath('data.conversation_id', $response->json('data.conversation_id'));
        Http::assertSent(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')
            && count($request['messages']) === 4
            && $request['messages'][2] === ['role' => 'assistant', 'content' => 'Yes, we have free wifi.']);
        $this->assertSame(4, ChatMessage::query()->count());
    }

    public function test_books_a_table_through_tool_calls(): void
    {
        $details = ['customer_name' => 'Aisyah', 'phone' => '012-345 6789', 'date' => '2026-11-12', 'time' => '19:30', 'party_size' => 3];
        $this->fakeOllama([
            $this->toolCall('check_booking_availability', ['date' => '2026-11-12', 'time' => '19:30', 'party_size' => 3]),
            $this->toolCall('create_booking', [...$details, 'customer_confirmed' => true]),
            ['content' => 'Your table is booked.'],
        ]);

        $response = $this->postJson('/api/v1/customer/chat', ['message' => 'Yes please book it'])
            ->assertOk()
            ->assertJsonPath('data.reply', 'Your table is booked.')
            ->assertJsonPath('data.booking.time', '19:30')
            ->assertJsonPath('data.booking.party_size', 3)
            ->assertJsonMissingPath('data.booking.phone');

        $reservation = Reservation::query()->sole();
        $this->assertSame('chatbot', $reservation->source);
        $this->assertSame($response->json('data.booking.reference'), $reservation->reference);
        Http::assertSent(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')
            && ($request['messages'][3]['role'] ?? null) === 'tool'
            && str_contains($request['messages'][3]['content'], '"available":true'));
    }

    public function test_booking_tools_refuse_unconfirmed_or_invalid_requests(): void
    {
        $this->fakeOllama([
            $this->toolCall('create_booking', ['customer_name' => 'Aisyah', 'phone' => '0123456789', 'date' => '2026-11-12', 'time' => '19:30', 'party_size' => 3, 'customer_confirmed' => false]),
            $this->toolCall('check_booking_availability', ['date' => 'tomorrow', 'time' => '8pm', 'party_size' => 2]),
            $this->toolCall('find_booking', ['reference' => 'ABCDEF', 'phone' => '000']),
            ['content' => 'Please confirm the details first.'],
        ]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Book me a table for 3 tomorrow 7:30pm'])->assertOk();

        $this->assertSame(0, Reservation::query()->count());
        Http::assertSent(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')
            && count($request['messages']) === 8
            && str_contains($request['messages'][3]['content'], 'confirm before booking')
            && str_contains($request['messages'][5]['content'], 'date')
            && str_contains($request['messages'][7]['content'], 'No booking matches'));
    }

    public function test_an_invented_booking_reference_triggers_a_correction_round(): void
    {
        $this->fakeOllama([
            ['content' => 'Your booking is confirmed. Booking reference: K7M2QX'],
            $this->toolCall('create_booking', ['customer_name' => 'Lina', 'phone' => '012-777 8888', 'date' => '2026-11-12', 'time' => '19:00', 'party_size' => 2, 'customer_confirmed' => true]),
            ['content' => 'Done! Your booking reference is __REF__.'],
        ]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Yes, confirm'])->assertOk();

        $reservation = Reservation::query()->sole();
        Http::assertSent(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')
            && ($request['messages'][3]['role'] ?? null) === 'system'
            && str_contains($request['messages'][3]['content'], 'invented'));
        $this->assertNotSame('K7M2QX', $reservation->reference);
    }

    public function test_a_reference_invented_twice_is_never_shown_to_the_customer(): void
    {
        $this->fakeOllama([
            ['content' => 'Booked! Reference: AB12CD'],
            ['content' => 'Booked! Reference: ZZ99ZZ'],
        ]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Yes, confirm'])->assertOk()
            ->assertJsonPath('data.reply', 'Sorry, I could not complete that booking. Please say "confirm" to try again, or call us at 03-1111 2222.')
            ->assertJsonPath('data.booking', null);
        $this->assertSame(0, Reservation::query()->count());
    }

    public function test_references_the_customer_gave_are_not_treated_as_invented(): void
    {
        $this->fakeOllama([['content' => 'I could not find booking K7M2QX. Please check the reference.']]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Check booking k7m2qx please'])->assertOk()
            ->assertJsonPath('data.reply', 'I could not find booking K7M2QX. Please check the reference.');
        $this->assertCount(1, Http::recorded(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')));
    }

    public function test_finds_and_cancels_a_booking_only_with_the_matching_phone(): void
    {
        $reservation = Reservation::query()->create([
            'reference' => 'K7M2QX', 'customer_name' => 'Daniel', 'phone' => '016-555 0102', 'party_size' => 2,
            'starts_at' => '2026-11-12 11:00:00', 'ends_at' => '2026-11-12 12:30:00', 'status' => 'confirmed', 'source' => 'chatbot',
        ]);
        $this->fakeOllama([
            $this->toolCall('cancel_booking', ['reference' => 'k7m2qx', 'phone' => '0165550199']),
            $this->toolCall('cancel_booking', ['reference' => 'k7m2qx', 'phone' => '+0165550102']),
            ['content' => 'Your booking is cancelled.'],
        ]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Cancel K7M2QX'])->assertOk();

        $this->assertSame('cancelled', $reservation->refresh()->status);
    }

    public function test_top_items_tool_ranks_recent_orders_of_available_items(): void
    {
        $category = MenuCategory::factory()->create(['is_active' => true]);
        MenuItem::factory()->create(['menu_category_id' => $category->id, 'name' => 'Nasi Lemak', 'is_available' => true]);
        MenuItem::factory()->create(['menu_category_id' => $category->id, 'name' => 'Flat White', 'is_available' => true]);
        MenuItem::factory()->create(['menu_category_id' => $category->id, 'name' => 'Old Special', 'is_available' => false]);
        $order = Order::factory()->create(['dining_table_id' => DiningTable::query()->first()->id, 'created_by' => null]);
        $order->items()->createMany([
            ['name' => 'Flat White', 'unit_price' => 10, 'quantity' => 2, 'line_total' => 20, 'is_drink' => true, 'status' => 'served'],
            ['name' => 'Nasi Lemak', 'unit_price' => 10, 'quantity' => 5, 'line_total' => 50, 'is_drink' => false, 'status' => 'served'],
            ['name' => 'Old Special', 'unit_price' => 10, 'quantity' => 9, 'line_total' => 90, 'is_drink' => false, 'status' => 'served'],
        ]);
        $this->fakeOllama([$this->toolCall('get_top_items', ['limit' => 3]), ['content' => 'Try the Nasi Lemak.']]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'What is popular?'])->assertOk();

        Http::assertSent(fn (Request $request): bool => str_ends_with($request->url(), '/api/chat')
            && ($request['messages'][3]['content'] ?? '') === '{"period":"last 30 days","most_ordered_first":["Nasi Lemak","Flat White"]}');
    }

    public function test_returns_a_friendly_message_when_ollama_is_offline(): void
    {
        Http::fake(['*' => Http::failedConnection()]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'What time do you open?'])
            ->assertOk()
            ->assertJsonPath('data.offline', true)
            ->assertJsonPath('data.reply', 'Our assistant is offline right now. Please call us at 03-1111 2222 or ask our staff.');
        $this->assertSame(0, ChatMessage::query()->count());
    }

    public function test_validates_messages_and_limits_conversation_length(): void
    {
        $this->postJson('/api/v1/customer/chat', ['message' => str_repeat('a', 501)])->assertUnprocessable();
        $this->postJson('/api/v1/customer/chat', ['message' => ''])->assertUnprocessable();

        RateLimiter::for('customer-chat', fn () => Limit::none());
        $this->fakeOllama(array_fill(0, 31, ['content' => 'ok']));
        $conversationId = null;
        for ($i = 0; $i < 30; $i++) {
            $conversationId = $this->postJson('/api/v1/customer/chat', array_filter(['conversation_id' => $conversationId, 'message' => "hi $i"]))
                ->assertOk()->json('data.conversation_id');
        }
        $this->postJson('/api/v1/customer/chat', ['conversation_id' => $conversationId, 'message' => 'one more'])
            ->assertUnprocessable()->assertJsonPath('message', 'This chat is full. Start a new chat to continue.');
    }

    public function test_flags_unmatched_questions_and_falls_back_to_keyword_search(): void
    {
        Http::fake(['*/api/embed' => Http::response(['error' => 'model "bge-m3" not found'], 404), '*/api/chat' => Http::response(['message' => ['content' => 'I am not sure.']])]);

        $this->postJson('/api/v1/customer/chat', ['message' => 'Do you sell durian cake today?'])->assertOk();
        $this->assertTrue(ChatMessage::query()->where('role', 'user')->sole()->low_confidence);

        $result = app(KnowledgeSearch::class)->search('wifi password');
        $this->assertTrue($result['confident']);
        $this->assertStringContainsString('Do you have wifi?', $result['chunks'][0]['content']);
        $this->assertNull(KnowledgeChunk::query()->where('source_key', 'like', 'faq:%')->value('embedding'));
    }

    public function test_index_includes_menu_and_skips_unchanged_chunks(): void
    {
        $category = MenuCategory::factory()->create(['name' => 'Coffee', 'is_active' => true]);
        MenuItem::factory()->create(['menu_category_id' => $category->id, 'name' => 'Flat White', 'price' => 12, 'is_available' => true, 'is_drink' => true,
            'drink_options' => ['temperature' => true, 'sugar' => false, 'ice' => false, 'sizes' => ['standard', 'large']]]);
        $this->fakeOllama([]);
        $indexer = app(KnowledgeIndexer::class);

        $first = $indexer->sync();
        $this->assertNull($first['error']);
        $this->assertSame($first['chunks'], $first['embedded']);
        $this->assertStringContainsString('Flat White. Category: Coffee. Price: MYR 12.00', KnowledgeChunk::query()->where('source_key', 'like', 'menu:%')->where('source_key', '!=', 'menu:overview')->value('content'));
        $this->assertStringContainsString('Coffee: Flat White (MYR 12.00)', KnowledgeChunk::query()->where('source_key', 'menu:overview')->value('content'));

        $this->assertSame(0, $indexer->sync()['embedded']);
        FaqEntry::query()->first()->update(['answer' => 'Yes, ask staff for the password.']);
        $this->assertSame(1, $indexer->sync()['embedded']);
    }
}
