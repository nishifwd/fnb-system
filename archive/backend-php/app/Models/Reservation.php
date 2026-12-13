<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Reservation extends Model
{
    public const CONFIRMED = 'confirmed';

    public const SEATED = 'seated';

    public const CANCELLED = 'cancelled';

    public const NO_SHOW = 'no_show';

    /** Statuses that keep a table occupied for the booked time. */
    public const ACTIVE_STATUSES = [self::CONFIRMED, self::SEATED];

    protected $fillable = ['reference', 'customer_name', 'phone', 'party_size', 'starts_at', 'ends_at', 'dining_table_id', 'status', 'note', 'source'];

    protected function casts(): array
    {
        return ['starts_at' => 'datetime', 'ends_at' => 'datetime', 'party_size' => 'integer'];
    }

    public function table(): BelongsTo
    {
        return $this->belongsTo(DiningTable::class, 'dining_table_id');
    }
}
