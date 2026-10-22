<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\DiningTableResource;
use App\Models\DiningTable;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

class DiningTableController extends Controller
{
    public function index(): AnonymousResourceCollection
    {
        return DiningTableResource::collection(
            DiningTable::query()->orderBy('label')->get(),
        );
    }

    public function store(Request $request): DiningTableResource
    {
        $table = DiningTable::query()->create($this->validatedData($request));

        return new DiningTableResource($table);
    }

    public function show(DiningTable $diningTable): DiningTableResource
    {
        return new DiningTableResource($diningTable);
    }

    public function update(Request $request, DiningTable $diningTable): DiningTableResource
    {
        $diningTable->update($this->validatedData($request, $diningTable));

        return new DiningTableResource($diningTable);
    }

    public function destroy(DiningTable $diningTable): Response|JsonResponse
    {
        if ($diningTable->orders()->exists() || $diningTable->visits()->exists()) {
            return response()->json(['message' => 'This table has visit or order history and cannot be deleted.'], 409);
        }

        $diningTable->delete();

        return response()->noContent();
    }

    public function updateQr(Request $request, DiningTable $diningTable): DiningTableResource
    {
        $data = $request->validate(['qr_enabled' => ['required', 'boolean']]);
        $diningTable->update($data);

        return new DiningTableResource($diningTable);
    }

    public function rotateQr(DiningTable $diningTable): DiningTableResource
    {
        $diningTable->forceFill(['qr_token' => Str::random(64)])->save();

        return new DiningTableResource($diningTable);
    }

    /** @return array{floor_area_id: int, label: string, capacity: int, shape: string, rotation: int, position_x: float, position_y: float} */
    private function validatedData(Request $request, ?DiningTable $table = null): array
    {
        return $request->validate([
            'floor_area_id' => ['required', 'integer', 'exists:floor_areas,id'],
            'label' => ['required', 'string', 'max:50', Rule::unique('dining_tables', 'label')->ignore($table?->id)],
            'capacity' => ['required', 'integer', 'between:1,20'],
            'shape' => ['required', Rule::in(['round', 'square', 'rectangle'])],
            'rotation' => ['required', 'integer', Rule::in([0, 90, 180, 270])],
            'position_x' => ['required', 'numeric', 'between:0,100'],
            'position_y' => ['required', 'numeric', 'between:0,100'],
        ]);
    }
}
