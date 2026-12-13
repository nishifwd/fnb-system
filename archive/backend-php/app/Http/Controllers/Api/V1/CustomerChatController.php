<?php

namespace App\Http\Controllers\Api\V1;

use App\Chat\AssistantUnavailable;
use App\Chat\ChatAssistant;
use App\Http\Controllers\Controller;
use App\Models\BusinessProfile;
use App\Models\ChatConversation;
use App\Models\DiningTable;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;

class CustomerChatController extends Controller
{
    private const MAX_MESSAGES_PER_CONVERSATION = 30;

    public function info(): JsonResponse
    {
        $business = BusinessProfile::query()->first();

        return response()->json(['data' => [
            'business_name' => $business?->name ?? 'F&B System',
            'brand_color' => $business?->brand_color ?? '#173e31',
            'phone' => $business?->phone,
            'bookings_enabled' => $business !== null && $business->service_mode !== 'takeaway',
        ]]);
    }

    public function send(Request $request, ChatAssistant $assistant): JsonResponse
    {
        $data = $request->validate([
            'conversation_id' => ['nullable', 'uuid'],
            'message' => ['required', 'string', 'max:500'],
            'table_token' => ['nullable', 'string', 'max:100'],
        ]);

        $conversation = isset($data['conversation_id'])
            ? ChatConversation::query()->where('public_id', $data['conversation_id'])->first()
            : null;
        if (! $conversation) {
            $table = isset($data['table_token']) ? DiningTable::query()->where('qr_token', $data['table_token'])->first() : null;
            $conversation = ChatConversation::query()->create([
                'public_id' => (string) Str::uuid(),
                'dining_table_id' => $table?->id,
            ]);
        }

        if ($conversation->messages()->where('role', 'user')->count() >= self::MAX_MESSAGES_PER_CONVERSATION) {
            return response()->json(['message' => 'This chat is full. Start a new chat to continue.'], 422);
        }

        try {
            $reply = $assistant->reply($conversation, trim($data['message']));
        } catch (AssistantUnavailable $exception) {
            Log::warning('Chat assistant unavailable: '.$exception->getMessage());
            $phone = BusinessProfile::query()->first()?->phone;

            return response()->json(['data' => [
                'conversation_id' => $conversation->public_id,
                'reply' => 'Our assistant is offline right now. '.($phone ? "Please call us at $phone or ask our staff." : 'Please ask our staff for help.'),
                'booking' => null,
                'offline' => true,
            ]]);
        }

        return response()->json(['data' => [
            'conversation_id' => $conversation->public_id,
            'reply' => $reply->text,
            'booking' => $reply->booking,
            'offline' => false,
        ]]);
    }
}
