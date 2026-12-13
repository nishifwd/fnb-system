<?php

namespace App\Chat;

use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\ReservationBooking;

/**
 * Plain-text facts about the restaurant, shared by the system prompt and the knowledge index.
 */
class BusinessFacts
{
    /**
     * @return array<string, string>
     */
    public static function for(?BusinessProfile $business): array
    {
        if (! $business) {
            return ['contact' => 'The restaurant has not entered its business details yet.'];
        }

        $serviceModes = [
            'both' => 'Dine-in and takeaway',
            'dine_in' => 'Dine-in only',
            'takeaway' => 'Takeaway only',
        ];
        $largestTable = DiningTable::query()->max('capacity');

        return [
            'contact' => implode("\n", array_filter([
                'Name: '.$business->name,
                $business->address ? 'Address: '.$business->address : null,
                $business->phone ? 'Phone: '.$business->phone : null,
            ])),
            'hours' => "Opening hours ({$business->timezone}):\n".$business->hoursSummary(),
            'halal' => 'Halal status: '.$business->halalSummary(),
            'service' => implode("\n", [
                'Order types: '.($serviceModes[$business->service_mode ?? 'both'] ?? 'Dine-in and takeaway'),
                'Dine-in customers order with the QR code on their table or through a waiter.',
                "Prices are in {$business->currency}. Service charge: {$business->service_charge_rate}%. Tax: {$business->tax_rate}%.",
                'Payment at the counter: cash, card, or QR payment.',
            ]),
            'bookings' => $business->service_mode === 'takeaway'
                ? 'Table bookings: not available, the restaurant is takeaway only.'
                : sprintf(
                    'Table bookings: available up to %d days ahead. Each booking holds a table for %d minutes. %s',
                    ReservationBooking::MAX_DAYS_AHEAD,
                    ReservationBooking::DURATION_MINUTES,
                    $largestTable ? "The largest table seats $largestTable people." : 'No tables are set up yet.',
                ),
        ];
    }
}
