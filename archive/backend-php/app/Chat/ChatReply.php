<?php

namespace App\Chat;

final readonly class ChatReply
{
    /**
     * @param  array<string, mixed>|null  $booking  A booking created during this reply.
     */
    public function __construct(public string $text, public ?array $booking = null) {}
}
