<?php

namespace App\Models;

use App\Chat\KnowledgeIndexer;
use Database\Factories\MenuItemFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class MenuItem extends Model
{
    /** @use HasFactory<MenuItemFactory> */
    use HasFactory;

    protected $fillable = ['menu_category_id', 'name', 'description', 'price', 'is_available', 'sort_order', 'is_drink', 'drink_options'];

    protected static function booted(): void
    {
        static::saved(fn () => KnowledgeIndexer::markStale());
        static::deleted(fn () => KnowledgeIndexer::markStale());
    }

    protected function casts(): array
    {
        return ['price' => 'decimal:2', 'is_available' => 'boolean', 'is_drink' => 'boolean', 'drink_options' => 'array'];
    }

    public function category(): BelongsTo
    {
        return $this->belongsTo(MenuCategory::class, 'menu_category_id');
    }

    public function imageUrl(): ?string
    {
        return $this->image_path
            ? '/api/v1/items/'.$this->id.'/image?v='.sha1($this->image_path)
            : null;
    }
}
