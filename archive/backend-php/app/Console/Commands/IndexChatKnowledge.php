<?php

namespace App\Console\Commands;

use App\Chat\KnowledgeIndexer;
use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;

#[Signature('chat:index')]
#[Description('Rebuild the chatbot knowledge index (business facts, menu, FAQ) with local Ollama embeddings')]
class IndexChatKnowledge extends Command
{
    public function handle(KnowledgeIndexer $indexer): int
    {
        $result = $indexer->sync();
        $this->info("Knowledge chunks: {$result['chunks']} · newly embedded: {$result['embedded']} · removed: {$result['removed']}");

        if ($result['error']) {
            $this->warn($result['error']);
            $this->warn('Chunks were saved without embeddings, so the chatbot falls back to keyword search until Ollama is running.');

            return self::FAILURE;
        }

        return self::SUCCESS;
    }
}
