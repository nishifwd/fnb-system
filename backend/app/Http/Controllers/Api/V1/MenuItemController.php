<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\MenuItemResource;
use App\Models\MenuItem;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;
use Illuminate\Validation\ValidationException;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

class MenuItemController extends Controller
{
    public function index(): AnonymousResourceCollection
    {
        return MenuItemResource::collection(
            MenuItem::query()->orderBy('menu_category_id')->orderBy('sort_order')->orderBy('name')->get(),
        );
    }

    public function store(Request $request): MenuItemResource
    {
        $item = MenuItem::query()->create($this->validatedData($request));

        return new MenuItemResource($item);
    }

    public function show(MenuItem $menuItem): MenuItemResource
    {
        return new MenuItemResource($menuItem);
    }

    public function update(Request $request, MenuItem $menuItem): MenuItemResource
    {
        $menuItem->update($this->validatedData($request, $menuItem));

        return new MenuItemResource($menuItem);
    }

    public function destroy(MenuItem $menuItem): Response
    {
        $imagePath = $menuItem->image_path;
        $menuItem->delete();
        if ($imagePath) {
            Storage::disk('local')->delete($imagePath);
        }

        return response()->noContent();
    }

    public function image(MenuItem $menuItem): BinaryFileResponse
    {
        $path = $menuItem->image_path;
        abort_unless($path && Storage::disk('local')->exists($path), 404);

        return response()->file(Storage::disk('local')->path($path), [
            'Cache-Control' => 'no-store',
            'X-Content-Type-Options' => 'nosniff',
        ]);
    }

    public function uploadImage(Request $request, MenuItem $menuItem): MenuItemResource
    {
        $request->validate(['image' => ['required', 'image', 'mimes:png,jpeg,webp', 'max:2048']]);
        $path = $request->file('image')->store('menu-item-images', 'local');
        abort_unless($path, 500, 'Could not save the menu image.');

        $previous = $menuItem->image_path;
        $menuItem->image_path = $path;
        $menuItem->save();
        if ($previous) {
            Storage::disk('local')->delete($previous);
        }

        return new MenuItemResource($menuItem);
    }

    public function removeImage(MenuItem $menuItem): Response
    {
        $path = $menuItem->image_path;
        $menuItem->image_path = null;
        $menuItem->save();
        if ($path) {
            Storage::disk('local')->delete($path);
        }

        return response()->noContent();
    }

    /** @return array<string, mixed> */
    private function validatedData(Request $request, ?MenuItem $item = null): array
    {
        $data = $request->validate([
            'menu_category_id' => ['required', 'integer', 'exists:menu_categories,id'],
            'name' => ['required', 'string', 'max:255'],
            'description' => ['nullable', 'string', 'max:2000'],
            'price' => ['required', 'numeric', 'min:0', 'max:99999999.99'],
            'is_available' => ['required', 'boolean'],
            'is_drink' => ['required', 'boolean'],
            'drink_options' => ['nullable', 'array:temperature,sugar,ice,sizes'],
            'drink_options.temperature' => ['boolean'],
            'drink_options.sugar' => ['boolean'],
            'drink_options.ice' => ['boolean'],
            'drink_options.sizes' => ['array', 'max:3'],
            'drink_options.sizes.*' => ['string', Rule::in(['small', 'standard', 'large']), 'distinct'],
            'sort_order' => ['sometimes', 'integer', 'min:0'],
        ]);

        $data['sort_order'] ??= $item && $item->menu_category_id === (int) $data['menu_category_id']
            ? $item->sort_order
            : ((MenuItem::query()->where('menu_category_id', $data['menu_category_id'])->max('sort_order') ?? -1) + 1);

        $options = $data['drink_options'] ?? [];
        if (! $data['is_drink']) {
            if ($options !== []) {
                throw ValidationException::withMessages(['drink_options' => 'Drink options are only available for drinks.']);
            }
            $data['drink_options'] = null;

            return $data;
        }

        $data['drink_options'] = [
            'temperature' => $options['temperature'] ?? false,
            'sugar' => $options['sugar'] ?? false,
            'ice' => $options['ice'] ?? false,
            'sizes' => array_values(array_unique(['standard', ...($options['sizes'] ?? [])])),
        ];

        return $data;
    }
}
