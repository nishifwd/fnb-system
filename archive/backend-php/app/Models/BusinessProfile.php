<?php

namespace App\Models;

use App\Chat\KnowledgeIndexer;
use Carbon\CarbonImmutable;
use Carbon\CarbonInterface;
use Database\Factories\BusinessProfileFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

class BusinessProfile extends Model
{
    public const DAYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];

    public const HALAL_STATUSES = ['certified', 'muslim_friendly', 'no_pork_no_lard', 'not_stated'];

    public const DEFAULT_TIMEZONE = 'Asia/Kuala_Lumpur';

    /** @use HasFactory<BusinessProfileFactory> */
    use HasFactory;

    protected $attributes = ['brand_color' => '#173e31', 'timezone' => self::DEFAULT_TIMEZONE, 'halal_status' => 'not_stated'];

    protected $fillable = [
        'name', 'phone', 'address', 'currency', 'service_mode', 'service_charge_rate', 'tax_rate', 'brand_color',
        'timezone', 'opening_hours', 'halal_status', 'halal_note', 'about',
    ];

    protected static function booted(): void
    {
        static::saved(fn () => KnowledgeIndexer::markStale());
    }

    protected function casts(): array
    {
        return ['service_charge_rate' => 'decimal:2', 'tax_rate' => 'decimal:2', 'opening_hours' => 'array'];
    }

    public function localNow(): CarbonImmutable
    {
        return CarbonImmutable::now($this->timezone ?: self::DEFAULT_TIMEZONE);
    }

    /**
     * Opening hours for the calendar day of the given local date, or null when closed or not set.
     *
     * @return array{open: string, close: string}|null
     */
    public function hoursOn(CarbonInterface $localDate): ?array
    {
        $day = ($this->opening_hours ?? [])[strtolower($localDate->format('D'))] ?? null;
        if (! is_array($day) || ($day['closed'] ?? false) || empty($day['open']) || empty($day['close'])) {
            return null;
        }

        return ['open' => $day['open'], 'close' => $day['close']];
    }

    public function isOpenAt(CarbonInterface $localMoment): bool
    {
        $hours = $this->hoursOn($localMoment);
        $time = $localMoment->format('H:i');

        return $hours !== null && $time >= $hours['open'] && $time < $hours['close'];
    }

    public function hoursSummary(): string
    {
        if (! $this->opening_hours) {
            return 'Opening hours have not been set.';
        }

        $names = ['mon' => 'Monday', 'tue' => 'Tuesday', 'wed' => 'Wednesday', 'thu' => 'Thursday', 'fri' => 'Friday', 'sat' => 'Saturday', 'sun' => 'Sunday'];
        $lines = [];
        foreach ($names as $key => $name) {
            $day = $this->opening_hours[$key] ?? null;
            $lines[] = ! is_array($day) || ($day['closed'] ?? false) || empty($day['open'])
                ? "$name: closed"
                : "$name: {$day['open']} to {$day['close']}";
        }

        return implode("\n", $lines);
    }

    public function halalSummary(): string
    {
        $summary = match ($this->halal_status) {
            'certified' => 'The restaurant is halal certified.',
            'muslim_friendly' => 'The restaurant is Muslim-friendly (no pork and no lard) but is not halal certified.',
            'no_pork_no_lard' => 'The restaurant serves no pork and no lard. It is not halal certified.',
            default => 'The restaurant has not stated its halal status. Customers should ask staff directly.',
        };

        return $this->halal_note ? $summary.' Owner note: '.$this->halal_note : $summary;
    }
}
