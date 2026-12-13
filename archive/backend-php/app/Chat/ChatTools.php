<?php

namespace App\Chat;

use App\MenuPopularity;
use App\ReservationBooking;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\ValidationException;

/**
 * Actions the model may request. Every rule is enforced here in PHP, never trusted to the model.
 */
class ChatTools
{
    /** @var array<string, mixed>|null */
    private ?array $createdBooking = null;

    /** @var list<string> Booking references returned by tools during this reply. */
    private array $references = [];

    public function __construct(private ReservationBooking $booking, private string $timezone) {}

    /**
     * @return list<array<string, mixed>>
     */
    public function definitions(): array
    {
        $date = ['type' => 'string', 'description' => 'Date in YYYY-MM-DD format, for example 2026-11-14'];
        $time = ['type' => 'string', 'description' => '24-hour time in HH:MM format, for example 19:30'];
        $partySize = ['type' => 'integer', 'description' => 'Number of people'];
        $reference = ['type' => 'string', 'description' => 'The six character booking reference the customer gives you'];
        $phone = ['type' => 'string', 'description' => 'Phone number used for the booking'];

        return [
            $this->tool('get_top_items', 'Get the most ordered menu items from the last 30 days. Use for best seller, popular, or recommendation questions.', [
                'limit' => ['type' => 'integer', 'description' => 'How many items, 1 to 10. Default 5.'],
            ], []),
            $this->tool('check_booking_availability', 'Check if a table is free for a date, time, and party size. Always call this before create_booking.', [
                'date' => $date, 'time' => $time, 'party_size' => $partySize,
            ], ['date', 'time', 'party_size']),
            $this->tool('create_booking', 'Create a table booking. Only call after you repeated every detail and the customer clearly confirmed.', [
                'customer_name' => ['type' => 'string', 'description' => 'Customer name'],
                'phone' => ['type' => 'string', 'description' => 'Customer phone number'],
                'date' => $date, 'time' => $time, 'party_size' => $partySize,
                'note' => ['type' => 'string', 'description' => 'Optional special request, for example a baby chair'],
                'customer_confirmed' => ['type' => 'boolean', 'description' => 'true only if the customer said yes to your summary of the booking'],
            ], ['customer_name', 'phone', 'date', 'time', 'party_size', 'customer_confirmed']),
            $this->tool('find_booking', 'Look up an existing booking. Needs the booking reference and the phone number.', [
                'reference' => $reference, 'phone' => $phone,
            ], ['reference', 'phone']),
            $this->tool('cancel_booking', 'Cancel an existing booking after the customer confirmed they want to cancel.', [
                'reference' => $reference, 'phone' => $phone,
            ], ['reference', 'phone']),
        ];
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    public function run(string $name, array $arguments): array
    {
        try {
            return match ($name) {
                'get_top_items' => $this->topItems($arguments),
                'check_booking_availability' => $this->checkAvailability($arguments),
                'create_booking' => $this->createBooking($arguments),
                'find_booking' => $this->findBooking($arguments),
                'cancel_booking' => $this->cancelBooking($arguments),
                default => ['error' => "Unknown tool $name."],
            };
        } catch (ValidationException $exception) {
            return ['error' => collect($exception->errors())->flatten()->first() ?? 'The details are not valid.'];
        }
    }

    /**
     * @return array<string, mixed>|null
     */
    public function createdBooking(): ?array
    {
        return $this->createdBooking;
    }

    /**
     * @return list<string>
     */
    public function references(): array
    {
        return $this->references;
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    private function topItems(array $arguments): array
    {
        $names = MenuPopularity::topItemNames(max(1, min(10, (int) ($arguments['limit'] ?? 5))));

        return $names
            ? ['period' => 'last 30 days', 'most_ordered_first' => $names]
            : ['result' => 'There is not enough order history yet to name best sellers.'];
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    private function checkAvailability(array $arguments): array
    {
        $data = Validator::make($arguments, array_intersect_key(ReservationBooking::rules(), array_flip(['date', 'time', 'party_size'])))->validate();

        return $this->booking->check($data['date'], $data['time'], (int) $data['party_size']);
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    private function createBooking(array $arguments): array
    {
        if (($arguments['customer_confirmed'] ?? false) !== true && ($arguments['customer_confirmed'] ?? null) !== 'true') {
            return ['error' => 'Repeat the booking details to the customer and ask them to confirm before booking.'];
        }
        if ($this->createdBooking) {
            return ['error' => 'A booking was already created in this reply.', 'booking' => $this->createdBooking];
        }
        $data = Validator::make($arguments, ReservationBooking::rules())->validate();
        $reservation = $this->booking->book($data, 'chatbot');
        $this->createdBooking = ReservationBooking::present($reservation, $this->timezone, includePhone: false);
        $this->references[] = $reservation->reference;

        return ['booked' => true, 'booking' => $this->createdBooking];
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    private function findBooking(array $arguments): array
    {
        $reservation = $this->booking->find((string) ($arguments['reference'] ?? ''), (string) ($arguments['phone'] ?? ''));
        if ($reservation) {
            $this->references[] = $reservation->reference;
        }

        return $reservation
            ? ['booking' => ReservationBooking::present($reservation, $this->timezone, includePhone: false)]
            : ['error' => 'No booking matches that reference and phone number.'];
    }

    /**
     * @param  array<string, mixed>  $arguments
     * @return array<string, mixed>
     */
    private function cancelBooking(array $arguments): array
    {
        $reservation = $this->booking->find((string) ($arguments['reference'] ?? ''), (string) ($arguments['phone'] ?? ''));
        if (! $reservation) {
            return ['error' => 'No booking matches that reference and phone number.'];
        }
        $this->references[] = $reservation->reference;

        return ['cancelled' => true, 'booking' => ReservationBooking::present($this->booking->cancel($reservation), $this->timezone, includePhone: false)];
    }

    /**
     * @param  array<string, mixed>  $properties
     * @param  list<string>  $required
     * @return array<string, mixed>
     */
    private function tool(string $name, string $description, array $properties, array $required): array
    {
        return ['type' => 'function', 'function' => [
            'name' => $name,
            'description' => $description,
            'parameters' => ['type' => 'object', 'properties' => (object) $properties, 'required' => $required],
        ]];
    }
}
