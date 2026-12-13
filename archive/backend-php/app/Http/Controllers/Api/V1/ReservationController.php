<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Models\BusinessProfile;
use App\Models\Reservation;
use App\ReservationBooking;
use Carbon\CarbonImmutable;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;

class ReservationController extends Controller
{
    public function index(Request $request): JsonResponse
    {
        $request->validate(['date' => ['nullable', 'date_format:Y-m-d']]);
        $timezone = $this->timezone();
        $day = $request->filled('date')
            ? CarbonImmutable::createFromFormat('!Y-m-d', $request->string('date')->toString(), $timezone)
            : CarbonImmutable::now($timezone)->startOfDay();

        $reservations = Reservation::query()->with('table')
            ->where('starts_at', '>=', $day->utc())
            ->where('starts_at', '<', $day->addDay()->utc())
            ->orderBy('starts_at')->orderBy('id')->get();

        return response()->json(['data' => [
            'date' => $day->format('Y-m-d'),
            'reservations' => $reservations->map(fn (Reservation $reservation): array => ReservationBooking::present($reservation, $timezone)),
        ]]);
    }

    public function store(Request $request, ReservationBooking $booking): JsonResponse
    {
        $reservation = $booking->book($request->validate(ReservationBooking::rules()), 'staff');

        return response()->json(['data' => ReservationBooking::present($reservation->load('table'), $this->timezone())], 201);
    }

    public function updateStatus(Request $request, Reservation $reservation): JsonResponse
    {
        $data = $request->validate([
            'status' => ['required', Rule::in([Reservation::SEATED, Reservation::CANCELLED, Reservation::NO_SHOW])],
        ]);
        abort_unless($reservation->status === Reservation::CONFIRMED, 409, 'Only confirmed bookings can be updated.');
        $reservation->update($data);

        return response()->json(['data' => ReservationBooking::present($reservation->load('table'), $this->timezone())]);
    }

    private function timezone(): string
    {
        return BusinessProfile::query()->first()?->timezone ?: BusinessProfile::DEFAULT_TIMEZONE;
    }
}
