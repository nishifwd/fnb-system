<?php

namespace App;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\Reservation;
use Carbon\CarbonImmutable;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Str;
use Illuminate\Validation\ValidationException;

class ReservationBooking
{
    public const DURATION_MINUTES = 90;

    public const MAX_DAYS_AHEAD = 30;

    private const REFERENCE_ALPHABET = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789';

    /**
     * @return array<string, array<int, string>>
     */
    public static function rules(): array
    {
        return [
            'customer_name' => ['required', 'string', 'max:100'],
            'phone' => ['required', 'string', 'regex:/^\+?[0-9][0-9 \-]{6,19}$/'],
            'party_size' => ['required', 'integer', 'between:1,50'],
            'date' => ['required', 'date_format:Y-m-d'],
            'time' => ['required', 'date_format:H:i'],
            'note' => ['nullable', 'string', 'max:500'],
        ];
    }

    /**
     * @return array{available: bool, reason: ?string, alternatives: list<string>}
     */
    public function check(string $date, string $time, int $partySize): array
    {
        $business = BusinessProfile::query()->first();
        $start = $this->localStart($business, $date, $time);
        $problem = $this->problem($business, $start, $partySize)[1] ?? null;
        if ($problem === null && $this->freeTable($start, $partySize) === null) {
            $problem = 'All suitable tables are already booked at that time.';
        }

        return [
            'available' => $problem === null,
            'reason' => $problem,
            'alternatives' => $problem === null || $business === null ? [] : $this->alternatives($business, $start, $partySize),
        ];
    }

    /**
     * @param  array{customer_name: string, phone: string, party_size: int, date: string, time: string, note?: ?string}  $data
     */
    public function book(array $data, string $source): Reservation
    {
        $business = BusinessProfile::query()->first();
        $partySize = (int) $data['party_size'];
        $start = $this->localStart($business, $data['date'], $data['time']);
        if ($problem = $this->problem($business, $start, $partySize)) {
            throw ValidationException::withMessages([$problem[0] => $problem[1]]);
        }

        return DB::transaction(function () use ($data, $source, $start, $partySize): Reservation {
            $table = $this->freeTable($start, $partySize);
            if (! $table) {
                throw ValidationException::withMessages(['time' => 'All suitable tables are already booked at that time.']);
            }

            return Reservation::query()->create([
                'reference' => $this->newReference(),
                'customer_name' => trim($data['customer_name']),
                'phone' => trim($data['phone']),
                'party_size' => $partySize,
                'starts_at' => $start->utc(),
                'ends_at' => $start->addMinutes(self::DURATION_MINUTES)->utc(),
                'dining_table_id' => $table->id,
                'status' => Reservation::CONFIRMED,
                'note' => $data['note'] ?? null,
                'source' => $source,
            ]);
        });
    }

    /**
     * Find a booking only when both the reference and the phone number match.
     */
    public function find(string $reference, string $phone): ?Reservation
    {
        $reservation = Reservation::query()->where('reference', strtoupper(trim($reference)))->first();

        return $reservation && $this->digits($reservation->phone) === $this->digits($phone) && $this->digits($phone) !== ''
            ? $reservation
            : null;
    }

    public function cancel(Reservation $reservation): Reservation
    {
        if ($reservation->status !== Reservation::CONFIRMED || $reservation->starts_at->isPast()) {
            throw ValidationException::withMessages(['reference' => 'This booking can no longer be cancelled. Please call the restaurant.']);
        }
        $reservation->update(['status' => Reservation::CANCELLED]);

        return $reservation;
    }

    /**
     * @return array<string, mixed>
     */
    public static function present(Reservation $reservation, string $timezone, bool $includePhone = true): array
    {
        $start = $reservation->starts_at->toImmutable()->setTimezone($timezone);

        $summary = [
            'id' => $reservation->id,
            'reference' => $reservation->reference,
            'customer_name' => $reservation->customer_name,
            'phone' => $reservation->phone,
            'party_size' => $reservation->party_size,
            'date' => $start->format('Y-m-d'),
            'time' => $start->format('H:i'),
            'day' => $start->format('l, j F Y'),
            'table_label' => $reservation->table?->label,
            'status' => $reservation->status,
            'source' => $reservation->source,
            'note' => $reservation->note,
        ];
        if (! $includePhone) {
            unset($summary['id'], $summary['phone'], $summary['table_label'], $summary['source']);
        }

        return $summary;
    }

    private function localStart(?BusinessProfile $business, string $date, string $time): CarbonImmutable
    {
        $timezone = $business?->timezone ?: BusinessProfile::DEFAULT_TIMEZONE;
        $start = CarbonImmutable::createFromFormat('!Y-m-d H:i', "$date $time", $timezone);
        if (! $start || $start->format('Y-m-d H:i') !== "$date $time") {
            throw ValidationException::withMessages(['date' => 'Use a real date (YYYY-MM-DD) and time (HH:MM).']);
        }

        return $start;
    }

    /**
     * @return array{0: string, 1: string}|null
     */
    private function problem(?BusinessProfile $business, CarbonImmutable $start, int $partySize): ?array
    {
        if (! $business) {
            return ['date', 'Bookings are not available yet.'];
        }
        if ($business->service_mode === 'takeaway') {
            return ['date', 'This restaurant is takeaway only, so table bookings are not available.'];
        }
        $now = $business->localNow();
        if ($start->lessThanOrEqualTo($now)) {
            return ['time', 'That time has already passed. Choose a later time.'];
        }
        if ($start->greaterThan($now->addDays(self::MAX_DAYS_AHEAD))) {
            return ['date', 'Bookings can only be made up to '.self::MAX_DAYS_AHEAD.' days ahead.'];
        }

        $hours = $business->hoursOn($start);
        if ($hours === null) {
            return ['date', 'The restaurant is closed on '.$start->format('l, j F').'.'];
        }
        $lastStart = CarbonImmutable::createFromFormat('!Y-m-d H:i', $start->format('Y-m-d').' '.$hours['close'], $start->timezone)
            ->subMinutes(self::DURATION_MINUTES);
        if ($start->format('H:i') < $hours['open'] || $start->greaterThan($lastStart)) {
            return ['time', sprintf('On %s, bookings must start between %s and %s.', $start->format('l'), $hours['open'], $lastStart->format('H:i'))];
        }

        $largestTable = DiningTable::query()->max('capacity');
        if (! $largestTable) {
            return ['party_size', 'No tables are set up for bookings yet.'];
        }
        if ($partySize > $largestTable) {
            return ['party_size', "Our largest table seats $largestTable people. Please call the restaurant for bigger groups."];
        }

        return null;
    }

    private function freeTable(CarbonImmutable $start, int $partySize): ?DiningTable
    {
        $end = $start->addMinutes(self::DURATION_MINUTES);
        $busyTables = Reservation::query()
            ->whereIn('status', Reservation::ACTIVE_STATUSES)
            ->whereNotNull('dining_table_id')
            ->where('starts_at', '<', $end->utc())
            ->where('ends_at', '>', $start->utc())
            ->pluck('dining_table_id');

        return DiningTable::query()->where('capacity', '>=', $partySize)
            ->whereNotIn('id', $busyTables)
            ->orderBy('capacity')->orderBy('id')
            ->first();
    }

    /**
     * @return list<string>
     */
    private function alternatives(BusinessProfile $business, CarbonImmutable $start, int $partySize): array
    {
        $times = [];
        foreach ([30, -30, 60, -60, 90, -90, 120, -120] as $offset) {
            $candidate = $start->addMinutes($offset);
            if ($candidate->format('Y-m-d') !== $start->format('Y-m-d')) {
                continue;
            }
            if ($this->problem($business, $candidate, $partySize) === null && $this->freeTable($candidate, $partySize)) {
                $times[] = $candidate->format('H:i');
            }
            if (count($times) === 3) {
                break;
            }
        }
        sort($times);

        return $times;
    }

    private function newReference(): string
    {
        do {
            $reference = '';
            for ($i = 0; $i < 6; $i++) {
                $reference .= self::REFERENCE_ALPHABET[random_int(0, strlen(self::REFERENCE_ALPHABET) - 1)];
            }
        } while (Reservation::query()->where('reference', $reference)->exists());

        return $reference;
    }

    private function digits(string $phone): string
    {
        return Str::of($phone)->replaceMatches('/\D/', '')->toString();
    }
}
