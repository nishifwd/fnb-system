<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\BusinessProfileResource;
use App\Models\BusinessProfile;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;
use Illuminate\Validation\ValidationException;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

class BusinessProfileController extends Controller
{
    public function show(): BusinessProfileResource|JsonResponse
    {
        $profile = BusinessProfile::query()->find(1);

        return $profile
            ? new BusinessProfileResource($profile)
            : response()->json(['data' => null]);
    }

    public function branding(): JsonResponse
    {
        $profile = BusinessProfile::query()->find(1);

        return response()->json(['data' => [
            'name' => $profile?->name ?? 'F&B System',
            'brand_color' => $profile?->brand_color ?? '#173e31',
            'logo_version' => $profile?->logo_path ? sha1($profile->logo_path) : null,
        ]]);
    }

    public function update(Request $request): BusinessProfileResource
    {
        $data = $request->validate([
            'name' => ['required', 'string', 'max:255'],
            'phone' => ['nullable', 'string', 'max:50'],
            'address' => ['nullable', 'string', 'max:2000'],
            'currency' => ['required', 'regex:/^[A-Z]{3}$/'],
            'service_mode' => ['required', Rule::in(['dine_in', 'takeaway', 'both'])],
            'service_charge_rate' => ['sometimes', 'required', 'numeric', 'between:0,100', 'decimal:0,2'],
            'tax_rate' => ['sometimes', 'required', 'numeric', 'between:0,100', 'decimal:0,2'],
            'brand_color' => ['sometimes', 'required', 'regex:/^#[0-9A-Fa-f]{6}$/'],
            'timezone' => ['sometimes', 'required', 'timezone:all'],
            'opening_hours' => ['sometimes', 'nullable', 'array:'.implode(',', BusinessProfile::DAYS)],
            'opening_hours.*' => ['array:closed,open,close'],
            'opening_hours.*.closed' => ['required', 'boolean'],
            'opening_hours.*.open' => ['nullable', 'date_format:H:i'],
            'opening_hours.*.close' => ['nullable', 'date_format:H:i'],
            'halal_status' => ['sometimes', 'required', Rule::in(BusinessProfile::HALAL_STATUSES)],
            'halal_note' => ['sometimes', 'nullable', 'string', 'max:1000'],
            'about' => ['sometimes', 'nullable', 'string', 'max:3000'],
        ]);
        if (array_key_exists('opening_hours', $data) && $data['opening_hours'] !== null) {
            $data['opening_hours'] = $this->normalizedHours($data['opening_hours']);
        }

        $profile = BusinessProfile::query()->updateOrCreate(['id' => 1], $data);

        return new BusinessProfileResource($profile);
    }

    /**
     * @param  array<string, array{closed: bool, open?: ?string, close?: ?string}>  $hours
     * @return array<string, array{closed: bool, open: ?string, close: ?string}>
     */
    private function normalizedHours(array $hours): array
    {
        $normalized = [];
        foreach (BusinessProfile::DAYS as $day) {
            $entry = $hours[$day] ?? ['closed' => true];
            $closed = (bool) $entry['closed'];
            $open = $entry['open'] ?? null;
            $close = $entry['close'] ?? null;
            if (! $closed && (! $open || ! $close || $close <= $open)) {
                throw ValidationException::withMessages(["opening_hours.$day" => 'Enter an opening time before the closing time, or mark the day as closed.']);
            }
            $normalized[$day] = ['closed' => $closed, 'open' => $closed ? null : $open, 'close' => $closed ? null : $close];
        }

        return $normalized;
    }

    public function logo(): BinaryFileResponse
    {
        $path = BusinessProfile::query()->findOrFail(1)->logo_path;
        abort_unless($path && Storage::disk('local')->exists($path), 404);

        return response()->file(Storage::disk('local')->path($path), [
            'Cache-Control' => 'private, no-store',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }

    public function uploadLogo(Request $request): BusinessProfileResource
    {
        $request->validate(['logo' => ['required', 'image', 'mimes:png,jpeg,webp', 'max:2048']]);
        $profile = BusinessProfile::query()->findOrFail(1);
        $path = $request->file('logo')->store('business-logos', 'local');
        abort_unless($path, 500, 'Could not save the logo.');

        $previous = $profile->logo_path;
        $profile->logo_path = $path;
        $profile->save();
        if ($previous) {
            Storage::disk('local')->delete($previous);
        }

        return new BusinessProfileResource($profile);
    }

    public function removeLogo(): Response
    {
        $profile = BusinessProfile::query()->findOrFail(1);
        $path = $profile->logo_path;
        $profile->logo_path = null;
        $profile->save();
        if ($path) {
            Storage::disk('local')->delete($path);
        }

        return response()->noContent();
    }

    public function paymentQr(): BinaryFileResponse
    {
        $path = BusinessProfile::query()->findOrFail(1)->payment_qr_path;
        abort_unless($path && Storage::disk('local')->exists($path), 404);

        return response()->file(Storage::disk('local')->path($path), [
            'Cache-Control' => 'private, no-store',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }

    public function uploadPaymentQr(Request $request): BusinessProfileResource
    {
        $request->validate(['qr' => ['required', 'image', 'mimes:png,jpeg,webp', 'max:2048']]);
        $profile = BusinessProfile::query()->findOrFail(1);
        $path = $request->file('qr')->store('payment-qr', 'local');
        abort_unless($path, 500, 'Could not save payment QR image.');

        $previous = $profile->payment_qr_path;
        $profile->payment_qr_path = $path;
        $profile->save();
        if ($previous) {
            Storage::disk('local')->delete($previous);
        }

        return new BusinessProfileResource($profile);
    }

    public function removePaymentQr(): Response
    {
        $profile = BusinessProfile::query()->findOrFail(1);
        $path = $profile->payment_qr_path;
        $profile->payment_qr_path = null;
        $profile->save();
        if ($path) {
            Storage::disk('local')->delete($path);
        }

        return response()->noContent();
    }
}
