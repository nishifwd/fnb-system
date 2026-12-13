<?php

namespace App\Models;

use Database\Factories\DiningTableFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Str;

class DiningTable extends Model
{
    /** @use HasFactory<DiningTableFactory> */
    use HasFactory;

    protected $attributes = ['qr_enabled' => true];

    protected $fillable = ['floor_area_id', 'label', 'capacity', 'shape', 'rotation', 'position_x', 'position_y', 'qr_enabled', 'active_visit_id'];

    protected static function booted(): void
    {
        static::creating(function (DiningTable $table): void {
            $table->qr_token ??= Str::random(64);
        });
    }

    protected function casts(): array
    {
        return ['position_x' => 'decimal:2', 'position_y' => 'decimal:2', 'qr_enabled' => 'boolean'];
    }

    public function area(): BelongsTo
    {
        return $this->belongsTo(FloorArea::class, 'floor_area_id');
    }

    public function orders(): HasMany
    {
        return $this->hasMany(Order::class);
    }

    public function activeVisit(): BelongsTo
    {
        return $this->belongsTo(TableVisit::class, 'active_visit_id');
    }

    public function visits(): HasMany
    {
        return $this->hasMany(TableVisit::class);
    }
}
