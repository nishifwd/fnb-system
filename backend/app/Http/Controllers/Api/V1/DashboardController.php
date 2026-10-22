<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Models\BusinessProfile;
use App\Models\Order;
use Illuminate\Http\JsonResponse;

class DashboardController extends Controller
{
    public function show(): JsonResponse
    {
        $cents = 'CAST(ROUND(grand_total * 100) AS INTEGER)';
        $rows = Order::query()->whereNotNull('paid_at')->whereNotNull('grand_total')
            ->selectRaw('COALESCE(receipt_currency, currency) as currency, payment_method, COUNT(*) as order_count')
            ->selectRaw("SUM($cents) as total_cents")
            ->selectRaw("SUM(CASE WHEN paid_at >= ? THEN $cents ELSE 0 END) as last_7_days_cents", [now()->subDays(7)])
            ->selectRaw("SUM(CASE WHEN paid_at >= ? THEN $cents ELSE 0 END) as last_30_days_cents", [now()->subDays(30)])
            ->groupByRaw('COALESCE(receipt_currency, currency), payment_method')
            ->orderBy('currency')
            ->get();

        $currentCurrency = BusinessProfile::query()->first()?->currency ?? 'MYR';
        $currencies = [$currentCurrency => [
            'currency' => $currentCurrency,
            'total_cents' => 0,
            'last_7_days_cents' => 0,
            'last_30_days_cents' => 0,
            'paid_orders' => 0,
            'methods' => [],
        ]];
        foreach ($rows as $row) {
            $currency = $row->currency;
            $currencies[$currency] ??= [
                'currency' => $currency,
                'total_cents' => 0,
                'last_7_days_cents' => 0,
                'last_30_days_cents' => 0,
                'paid_orders' => 0,
                'methods' => [],
            ];
            $currencies[$currency]['total_cents'] += (int) $row->total_cents;
            $currencies[$currency]['last_7_days_cents'] += (int) $row->last_7_days_cents;
            $currencies[$currency]['last_30_days_cents'] += (int) $row->last_30_days_cents;
            $currencies[$currency]['paid_orders'] += (int) $row->order_count;
            $currencies[$currency]['methods'][] = [
                'method' => $row->payment_method,
                'total' => $this->money((int) $row->total_cents),
                'orders' => (int) $row->order_count,
            ];
        }

        return response()->json(['data' => ['currencies' => array_values(array_map(fn (array $totals): array => [
            'currency' => $totals['currency'],
            'total' => $this->money($totals['total_cents']),
            'last_7_days' => $this->money($totals['last_7_days_cents']),
            'last_30_days' => $this->money($totals['last_30_days_cents']),
            'paid_orders' => $totals['paid_orders'],
            'methods' => $totals['methods'],
        ], $currencies))]]);
    }

    private function money(int $cents): string
    {
        return number_format($cents / 100, 2, '.', '');
    }
}
