<?php

namespace App\Models;

use App\Chat\KnowledgeIndexer;
use Illuminate\Database\Eloquent\Model;

class FaqEntry extends Model
{
    protected $fillable = ['question', 'answer', 'is_active', 'sort_order'];

    protected static function booted(): void
    {
        static::saved(fn () => KnowledgeIndexer::markStale());
        static::deleted(fn () => KnowledgeIndexer::markStale());
    }

    protected function casts(): array
    {
        return ['is_active' => 'boolean'];
    }
}
