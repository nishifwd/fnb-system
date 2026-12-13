<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class KnowledgeChunk extends Model
{
    protected $fillable = ['source_key', 'source_type', 'content', 'content_hash', 'embedding', 'embedding_model'];

    protected function casts(): array
    {
        return ['embedding' => 'array'];
    }
}
