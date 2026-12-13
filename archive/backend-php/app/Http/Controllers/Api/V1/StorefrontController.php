<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\MenuPopularity;
use App\Models\BusinessProfile;
use App\Models\MenuCategory;
use App\Models\MenuItem;
use Carbon\CarbonImmutable;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Storage;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

/**
 * The public store page: who the restaurant is, when it is open, and what it serves.
 */
class StorefrontController extends Controller
{
    private const DAY_NAMES = [
        'mon' => 'Monday', 'tue' => 'Tuesday', 'wed' => 'Wednesday', 'thu' => 'Thursday',
        'fri' => 'Friday', 'sat' => 'Saturday', 'sun' => 'Sunday',
    ];

    private const HALAL_LABELS = [
        'certified' => 'Halal certified',
        'muslim_friendly' => 'Muslim-friendly',
        'no_pork_no_lard' => 'No pork, no lard',
    ];

    public function show(): JsonResponse
    {
        $business = BusinessProfile::query()->first();
        $now = $business?->localNow() ?? CarbonImmutable::now(BusinessProfile::DEFAULT_TIMEZONE);

        $menu = MenuCategory::query()->where('is_active', true)->orderBy('sort_order')->orderBy('id')
            ->with(['items' => fn ($query) => $query->where('is_available', true)->orderBy('sort_order')->orderBy('id')])
            ->get()
            ->filter(fn (MenuCategory $category): bool => $category->items->isNotEmpty())
            ->map(fn (MenuCategory $category): array => [
                'name' => $category->name,
                'items' => $category->items->map(fn (MenuItem $item): array => [
                    'id' => $item->id,
                    'name' => $item->name,
                    'description' => $item->description,
                    'price' => $item->price,
                    'image_url' => $item->imageUrl(),
                    'is_drink' => $item->is_drink,
                ])->values(),
            ])->values();

        return response()->json(['data' => [
            'name' => $business?->name ?? 'Our restaurant',
            'about' => $business?->about,
            'phone' => $business?->phone,
            'address' => $business?->address,
            'currency' => $business?->currency ?? 'MYR',
            'brand_color' => $business?->brand_color ?? '#173e31',
            'logo_url' => $business?->logo_path ? '/api/v1/customer/store/logo?v='.sha1($business->logo_path) : null,
            'halal' => [
                'label' => self::HALAL_LABELS[$business?->halal_status] ?? null,
                'note' => $business?->halal_note,
            ],
            'hours' => $this->weekHours($business),
            'today' => strtolower($now->format('D')),
            'local_time' => $now->format('H:i'),
            'open_now' => $business?->isOpenAt($now) ?? false,
            'status_text' => $business ? $this->statusText($business, $now) : null,
            'bookings_enabled' => $business !== null && $business->service_mode !== 'takeaway',
            'best_sellers' => MenuPopularity::topItemNames(6),
            'menu' => $menu,
        ]]);
    }

    public function logo(): BinaryFileResponse
    {
        $path = BusinessProfile::query()->first()?->logo_path;
        abort_unless($path && Storage::disk('local')->exists($path), 404);

        return response()->file(Storage::disk('local')->path($path), [
            'Cache-Control' => 'public, max-age=3600',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }

    /**
     * @return list<array{day: string, label: string, open: ?string, close: ?string}>
     */
    private function weekHours(?BusinessProfile $business): array
    {
        $week = [];
        foreach (self::DAY_NAMES as $day => $label) {
            $entry = ($business?->opening_hours ?? [])[$day] ?? null;
            $open = is_array($entry) && ! ($entry['closed'] ?? false) ? ($entry['open'] ?? null) : null;
            $close = $open ? ($entry['close'] ?? null) : null;
            $week[] = ['day' => $day, 'label' => $label, 'open' => $open, 'close' => $open && $close ? $close : null];
        }

        return $week;
    }

    /**
     * A short line such as "Open now · closes 22:00" or "Closed · opens Tuesday 10:00".
     */
    private function statusText(BusinessProfile $business, CarbonImmutable $now): ?string
    {
        if (! $business->opening_hours) {
            return null;
        }
        if ($business->isOpenAt($now)) {
            return 'Open now · closes '.$business->hoursOn($now)['close'];
        }

        $today = $business->hoursOn($now);
        if ($today && $now->format('H:i') < $today['open']) {
            return 'Closed · opens today '.$today['open'];
        }
        for ($offset = 1; $offset <= 7; $offset++) {
            $day = $now->addDays($offset);
            $hours = $business->hoursOn($day);
            if ($hours) {
                $when = $offset === 1 ? 'tomorrow' : $day->format('l');

                return "Closed · opens $when {$hours['open']}";
            }
        }

        return 'Closed';
    }
}
