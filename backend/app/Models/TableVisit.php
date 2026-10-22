<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Support\Facades\DB;

class TableVisit extends Model
{
    protected $fillable = ['dining_table_id', 'closed_at'];

    protected function casts(): array
    {
        return ['closed_at' => 'datetime'];
    }

    public function table(): BelongsTo
    {
        return $this->belongsTo(DiningTable::class, 'dining_table_id');
    }

    public function orders(): HasMany
    {
        return $this->hasMany(Order::class);
    }

    public static function openFor(DiningTable $table): self
    {
        return DB::transaction(function () use ($table): self {
            $table = DiningTable::query()->lockForUpdate()->findOrFail($table->id);
            if ($table->activeVisit) {
                return $table->activeVisit;
            }

            $visit = self::query()->create([
                'dining_table_id' => $table->id,
            ]);
            $table->update(['active_visit_id' => $visit->id]);

            return $visit;
        });
    }

    public function closeIfSettled(): bool
    {
        return DB::transaction(function (): bool {
            $table = DiningTable::query()->lockForUpdate()->findOrFail($this->dining_table_id);
            $visit = self::query()->findOrFail($this->id);
            if ($visit->closed_at || $table->active_visit_id !== $visit->id
                || ! $visit->orders()->exists()
                || $visit->orders()->whereNull('paid_at')->exists()
                || $visit->orders()->where('status', '!=', Order::SERVED)->exists()) {
                return false;
            }

            $visit->close();

            return true;
        });
    }

    public function close(): void
    {
        DB::transaction(function (): void {
            $this->update(['closed_at' => now()]);
            DiningTable::query()->whereKey($this->dining_table_id)->where('active_visit_id', $this->id)
                ->update(['active_visit_id' => null]);
        });
    }
}
