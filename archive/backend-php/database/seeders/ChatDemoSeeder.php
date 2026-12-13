<?php

namespace Database\Seeders;

use App\Chat\KnowledgeIndexer;
use App\Models\BusinessProfile;
use App\Models\FaqEntry;
use App\Models\MenuItem;
use App\Models\Order;
use App\Models\Reservation;
use App\ReservationBooking;
use Carbon\CarbonImmutable;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;

/**
 * Fictional sample data for testing the customer chatbot: hours, halal note, FAQs,
 * a month of paid orders (so best sellers exist), and upcoming bookings.
 */
class ChatDemoSeeder extends Seeder
{
    public const DEMO_ORDER_NOTE = 'Demo order for chatbot best sellers';

    public const DEMO_BOOKING_NOTE = 'Demo booking';

    public function run(ReservationBooking $booking, KnowledgeIndexer $indexer): void
    {
        $business = BusinessProfile::query()->find(1);
        if (! $business) {
            $this->command?->warn('Run BusinessProfileSeeder first.');

            return;
        }

        $this->seedBusinessDetails($business);
        $this->seedFaqs();
        $this->seedOrders($business);
        $this->seedReservations($business->refresh(), $booking);

        $result = $indexer->sync();
        $this->command?->info("Chat knowledge: {$result['chunks']} chunks, {$result['embedded']} embedded.");
        if ($result['error']) {
            $this->command?->warn($result['error'].' Run `php artisan chat:index` after starting Ollama.');
        }
    }

    private function seedBusinessDetails(BusinessProfile $business): void
    {
        $updates = [];
        if (! $business->opening_hours) {
            $weekday = ['closed' => false, 'open' => '10:00', 'close' => '22:00'];
            $weekend = ['closed' => false, 'open' => '09:00', 'close' => '23:00'];
            $updates['opening_hours'] = [
                'mon' => ['closed' => true, 'open' => null, 'close' => null],
                'tue' => $weekday, 'wed' => $weekday, 'thu' => $weekday,
                'fri' => ['closed' => false, 'open' => '10:00', 'close' => '23:00'],
                'sat' => $weekend, 'sun' => $weekend,
            ];
        }
        if ($business->halal_status === 'not_stated' && ! $business->halal_note) {
            $updates['halal_status'] = 'muslim_friendly';
            $updates['halal_note'] = 'Sample data: we do not serve pork or alcohol, and our chicken and beef come from halal-certified suppliers. Our own halal certification application is in progress.';
        }
        if (! $business->about) {
            $updates['about'] = 'Sample data: a cosy neighbourhood café serving specialty coffee, Malaysian favourites like nasi lemak, and fresh pastries baked every morning. Good for work, family meals, and small gatherings.';
        }
        if ($updates) {
            $business->update($updates);
        }
    }

    private function seedFaqs(): void
    {
        $faqs = [
            ['Is there parking nearby?', 'Yes. There is street parking in front of the café and a public car park about 2 minutes away on foot. Parking is free after 7 pm.'],
            ['Do you have wifi?', 'Yes, free wifi is available for customers. Ask our staff for the password.'],
            ['Which payment methods do you accept?', 'We accept cash, debit and credit cards, and QR payment (DuitNow) at the counter.'],
            ['Is there a prayer room (surau)?', 'We do not have our own surau, but the mall next door has a surau on the ground floor.'],
            ['Do you deliver?', 'We do not deliver ourselves. You can order takeaway at the counter and collect it.'],
            ['Can I celebrate a birthday or hold a small event?', 'Yes. Book a table for up to 6 people through this chat. For bigger groups or private events, please call us.'],
            ['Can I bring my own birthday cake?', 'Yes, you can bring your own cake. There is no cake-cutting fee for groups that book a table.'],
            ['Do you have baby chairs?', 'Yes, we have two baby chairs. Mention it in your booking note so we can keep one ready.'],
            ['Are pets allowed?', 'Small pets on a leash are welcome at our outdoor tables only.'],
            ['Do you have vegetarian options?', 'Yes. The Egg Mayo Toast, Butter Croissant, and Banana Bread are vegetarian. Our nasi lemak sambal contains anchovies.'],
            ['Do your dishes contain nuts?', 'Our nasi lemak is served with peanuts. Tell our staff about any allergy before ordering, because our kitchen handles nuts, eggs, dairy, and gluten.'],
            ['Is the food spicy?', 'Only the nasi lemak sambal is spicy. You can ask for sambal on the side.'],
            ['Is there a service charge?', 'Any service charge and tax are shown on your bill and calculated at checkout.'],
            ['Can I book a table?', 'Yes. Tell me the date, time, number of people, your name, and phone number, and I will check for a free table.'],
            ['How long can we stay after booking?', 'Each booking holds the table for 90 minutes. If nobody is waiting, you are welcome to stay longer.'],
            ['Is the café wheelchair accessible?', 'Yes. The entrance has a ramp and our indoor area is on the ground floor.'],
            ['Can I order online for dine-in?', 'Yes. After staff seat your table, scan the QR code on the table to order from your phone.'],
            ['Ada tempat letak kereta?', 'Ada. Terdapat parkir tepi jalan di depan kafe dan tempat letak kereta awam kira-kira 2 minit berjalan kaki.'],
            ['Boleh bayar guna QR?', 'Boleh. Kami terima tunai, kad, dan bayaran QR (DuitNow) di kaunter.'],
            ['Ada menu untuk kanak-kanak?', 'Tiada menu khas kanak-kanak, tetapi Egg Mayo Toast dan Banana Bread sesuai untuk kanak-kanak.'],
        ];

        foreach ($faqs as $sortOrder => [$question, $answer]) {
            FaqEntry::query()->firstOrCreate(['question' => $question], [
                'answer' => $answer,
                'is_active' => true,
                'sort_order' => $sortOrder,
            ]);
        }
    }

    private function seedOrders(BusinessProfile $business): void
    {
        if (Order::query()->where('note', self::DEMO_ORDER_NOTE)->exists()) {
            return;
        }

        // Weighted so a few items are clear best sellers.
        $weights = [
            'Nasi Lemak' => 30, 'Flat White' => 25, 'Iced Matcha Latte' => 18, 'Chicken Sandwich' => 12,
            'Butter Croissant' => 10, 'Americano' => 8, 'Lemon Iced Tea' => 6, 'Egg Mayo Toast' => 4,
            'Banana Bread' => 3, 'Espresso' => 2, 'Bottled Water' => 2,
        ];
        $items = MenuItem::query()->whereIn('name', array_keys($weights))->get()->keyBy('name');
        if ($items->isEmpty()) {
            $this->command?->warn('Run MenuItemSeeder first to create demo orders.');

            return;
        }
        $pool = [];
        foreach ($weights as $name => $weight) {
            if ($items->has($name)) {
                array_push($pool, ...array_fill(0, $weight, $name));
            }
        }

        mt_srand(2026);
        $customers = ['Aisyah', 'Daniel', 'Priya', 'Hafiz', 'Mei Ling', 'Arjun', 'Nurul', 'Kevin', 'Siti', 'Farid'];
        DB::transaction(function () use ($business, $items, $pool, $customers): void {
            for ($index = 0; $index < 60; $index++) {
                $createdAt = CarbonImmutable::now()->subDays(mt_rand(0, 29))->subMinutes(mt_rand(0, 600));
                $lines = [];
                $totalCents = 0;
                for ($line = 0, $count = mt_rand(1, 4); $line < $count; $line++) {
                    $item = $items[$pool[mt_rand(0, count($pool) - 1)]];
                    $quantity = mt_rand(1, 2);
                    $lineCents = (int) round((float) $item->price * 100) * $quantity;
                    $totalCents += $lineCents;
                    $lines[] = [
                        'menu_item_id' => $item->id,
                        'name' => $item->name,
                        'unit_price' => $item->price,
                        'quantity' => $quantity,
                        'line_total' => number_format($lineCents / 100, 2, '.', ''),
                        'preparation' => $item->is_drink ? ['temperature' => null, 'sugar' => null, 'ice' => null, 'size' => 'standard'] : null,
                        'remark' => null,
                        'is_drink' => $item->is_drink,
                        'status' => Order::SERVED,
                    ];
                }
                $total = number_format($totalCents / 100, 2, '.', '');
                $pickupName = $customers[$index % count($customers)];
                $order = Order::query()->forceCreate([
                    'status' => Order::SERVED,
                    'order_type' => Order::TAKEAWAY,
                    'pickup_name' => $pickupName,
                    'total' => $total,
                    'currency' => $business->currency,
                    'note' => self::DEMO_ORDER_NOTE,
                    'source' => 'staff',
                    'discount_amount' => '0.00',
                    'service_charge_amount' => '0.00',
                    'tax_amount' => '0.00',
                    'grand_total' => $total,
                    'receipt_service_charge_rate' => '0.00',
                    'receipt_tax_rate' => '0.00',
                    'payment_method' => ['cash', 'card', 'qr'][mt_rand(0, 2)],
                    'paid_at' => $createdAt->addMinutes(40),
                    'receipt_business_name' => $business->name,
                    'receipt_business_phone' => $business->phone,
                    'receipt_business_address' => $business->address,
                    'receipt_currency' => $business->currency,
                    'receipt_destination' => 'Takeaway · '.$pickupName,
                    'created_at' => $createdAt,
                    'updated_at' => $createdAt->addMinutes(40),
                ]);
                $order->items()->createMany($lines);
            }
        });
    }

    private function seedReservations(BusinessProfile $business, ReservationBooking $booking): void
    {
        if ($business->service_mode === 'takeaway' || Reservation::query()->where('note', 'like', self::DEMO_BOOKING_NOTE.'%')->exists()) {
            return;
        }

        $openDays = [];
        $today = $business->localNow()->startOfDay();
        for ($offset = 1; $offset <= 14 && count($openDays) < 6; $offset++) {
            $day = $today->addDays($offset);
            if ($business->hoursOn($day)) {
                $openDays[] = $day->format('Y-m-d');
            }
        }
        if (count($openDays) < 2) {
            return;
        }

        $guests = [
            ['Aisyah Rahman', '012-555 0101', 2, '12:30'],
            ['Daniel Tan', '016-555 0102', 4, '19:00'],
            ['Priya Nair', '017-555 0103', 2, '15:00'],
            ['Hafiz Ismail', '013-555 0104', 6, '18:30'],
            ['Mei Ling Wong', '011-555 0105', 3, '13:00'],
            ['Arjun Kumar', '019-555 0106', 2, '20:30'],
        ];
        foreach ($guests as $index => [$name, $phone, $partySize, $time]) {
            $this->tryBooking($booking, $name, $phone, $partySize, $openDays[$index % count($openDays)], $time);
        }

        // Fill every table at 20:00 on the second open day, so "fully booked" can be tested.
        $fullDay = $openDays[1];
        $fillers = [['Nurul Huda', '012-555 0107'], ['Kevin Lim', '016-555 0108'], ['Siti Aminah', '017-555 0109'], ['Farid Hassan', '013-555 0110']];
        foreach ($fillers as [$name, $phone]) {
            if (! $this->tryBooking($booking, $name, $phone, 2, $fullDay, '20:00')) {
                break;
            }
        }
        $this->command?->info("Demo bookings added. Every table is booked on $fullDay at 20:00.");
    }

    private function tryBooking(ReservationBooking $booking, string $name, string $phone, int $partySize, string $date, string $time): bool
    {
        try {
            $booking->book([
                'customer_name' => $name,
                'phone' => $phone,
                'party_size' => $partySize,
                'date' => $date,
                'time' => $time,
                'note' => self::DEMO_BOOKING_NOTE,
            ], 'staff');

            return true;
        } catch (ValidationException) {
            return false;
        }
    }
}
