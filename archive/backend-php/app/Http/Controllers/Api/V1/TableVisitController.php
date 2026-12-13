<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Http\Resources\OrderResource;
use App\Models\BusinessProfile;
use App\Models\DiningTable;
use App\Models\Order;
use App\Models\TableVisit;
use App\OrderBilling;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\Rule;
use Illuminate\Validation\ValidationException;

class TableVisitController extends Controller
{
    public function open(DiningTable $diningTable): JsonResponse
    {
        $visit = TableVisit::openFor($diningTable);

        return response()->json(['data' => [
            'id' => $visit->id,
            'table_id' => $diningTable->id,
        ]]);
    }

    public function close(DiningTable $diningTable): Response|JsonResponse
    {
        return DB::transaction(function () use ($diningTable): Response|JsonResponse {
            $table = DiningTable::query()->lockForUpdate()->findOrFail($diningTable->id);
            $visit = $table->activeVisit;
            abort_unless($visit, 404);
            if ($visit->orders()->whereNull('paid_at')->exists()) {
                return response()->json(['message' => 'Record payment for every order at this table before clearing it.'], 409);
            }

            $visit->close();

            return response()->noContent();
        });
    }

    public function bill(Request $request, TableVisit $tableVisit, OrderBilling $billing): JsonResponse
    {
        $data = $request->validate([
            'discount_amount' => ['sometimes', 'required', 'numeric', 'min:0', 'max:99999999.99', 'decimal:0,2'],
        ]);

        return response()->json(['data' => $this->preview($tableVisit, $billing, $data['discount_amount'] ?? '0')]);
    }

    public function pay(Request $request, TableVisit $tableVisit, OrderBilling $billing): JsonResponse
    {
        $data = $request->validate([
            'payment_method' => ['required', Rule::in(['cash', 'card', 'qr'])],
            'payment_reference' => ['nullable', 'string', 'max:100'],
            'confirmed_payment' => in_array($request->input('payment_method'), ['card', 'qr'], true)
                ? ['required', 'accepted'] : ['prohibited'],
            'discount_amount' => ['required', 'numeric', 'min:0', 'max:99999999.99', 'decimal:0,2'],
            'expected_grand_total' => ['required', 'numeric', 'min:0', 'max:99999999.99', 'decimal:0,2'],
        ]);

        return DB::transaction(function () use ($request, $tableVisit, $billing, $data): JsonResponse {
            DiningTable::query()->lockForUpdate()->findOrFail($tableVisit->dining_table_id);
            $visit = TableVisit::query()->lockForUpdate()->findOrFail($tableVisit->id);
            $bill = $this->preview($visit, $billing, $data['discount_amount']);
            if ((int) round((float) $data['expected_grand_total'] * 100) !== (int) round((float) $bill['grand_total'] * 100)) {
                return response()->json(['message' => 'The table bill changed. Review the updated amount before recording payment.'], 409);
            }

            foreach ($bill['orders'] as $entry) {
                $updated = Order::query()->whereKey($entry['order']['id'])->whereNull('paid_at')->update(
                    $billing->paymentAttributes($entry['bill'], $data['payment_method'], $data['payment_reference'] ?? null, $request->user()->id),
                );
                if ($updated !== 1) {
                    throw ValidationException::withMessages(['orders' => 'A table order changed. Refresh the bill and try again.']);
                }
            }

            $visit->closeIfSettled();
            $bill['payment_method'] = $data['payment_method'];
            $bill['payment_reference'] = $data['payment_reference'] ?? null;
            $bill['paid_at'] = now()->toIso8601String();

            return response()->json(['data' => $bill]);
        });
    }

    /** @return array<string, mixed> */
    private function preview(TableVisit $visit, OrderBilling $billing, string|int|float $discountAmount): array
    {
        abort_if($visit->closed_at || $visit->table->active_visit_id !== $visit->id, 409, 'This table visit has ended.');
        $orders = $visit->orders()->with(['table', 'items'])->whereNull('paid_at')->orderBy('id')->get();
        abort_if($orders->isEmpty(), 409, 'There are no unpaid orders for this table.');
        $currencies = $orders->pluck('currency')->unique();
        abort_if($currencies->count() !== 1, 409, 'Orders with different currencies must be paid separately.');
        $subtotalCents = $orders->sum(fn (Order $order): int => (int) round((float) $order->total * 100));
        $discountCents = (int) round((float) $discountAmount * 100);
        if ($discountCents > $subtotalCents) {
            throw ValidationException::withMessages(['discount_amount' => 'Discount cannot exceed the table subtotal.']);
        }

        $business = BusinessProfile::query()->first();
        $remainingDiscount = $discountCents;
        $entries = $orders->map(function (Order $order, int $index) use ($orders, $billing, $business, $discountCents, $subtotalCents, &$remainingDiscount): array {
            $orderCents = (int) round((float) $order->total * 100);
            $share = $index === $orders->count() - 1 ? $remainingDiscount
                : intdiv($discountCents * $orderCents, max(1, $subtotalCents));
            $remainingDiscount -= $share;

            return ['order' => (new OrderResource($order))->resolve(), 'bill' => $billing->preview($order, $business, $share)];
        });

        return [
            'visit_id' => $visit->id,
            'table_label' => $visit->table->label,
            'number' => sprintf('T-%06d', $visit->id),
            'currency' => $orders->first()->currency,
            'subtotal' => $this->sumBills($entries, 'subtotal'),
            'discount_amount' => $this->sumBills($entries, 'discount_amount'),
            'service_charge_amount' => $this->sumBills($entries, 'service_charge_amount'),
            'tax_amount' => $this->sumBills($entries, 'tax_amount'),
            'grand_total' => $this->sumBills($entries, 'grand_total'),
            'payment_qr_available' => $business?->payment_qr_path !== null,
            'payment_method' => null,
            'payment_reference' => null,
            'paid_at' => null,
            'orders' => $entries->all(),
        ];
    }

    /** @param Collection<int, array<string, mixed>> $entries */
    private function sumBills(Collection $entries, string $field): string
    {
        $cents = $entries->sum(fn (array $entry): int => (int) round((float) $entry['bill'][$field] * 100));

        return number_format($cents / 100, 2, '.', '');
    }
}
