<?php

use App\Http\Controllers\Api\V1\AuthController;
use App\Http\Controllers\Api\V1\BillingController;
use App\Http\Controllers\Api\V1\BusinessProfileController;
use App\Http\Controllers\Api\V1\CustomerChatController;
use App\Http\Controllers\Api\V1\CustomerTableOrderController;
use App\Http\Controllers\Api\V1\DashboardController;
use App\Http\Controllers\Api\V1\DiningTableController;
use App\Http\Controllers\Api\V1\FaqEntryController;
use App\Http\Controllers\Api\V1\FloorAreaController;
use App\Http\Controllers\Api\V1\FloorLayoutController;
use App\Http\Controllers\Api\V1\MenuCategoryController;
use App\Http\Controllers\Api\V1\MenuItemController;
use App\Http\Controllers\Api\V1\OrderController;
use App\Http\Controllers\Api\V1\ReservationController;
use App\Http\Controllers\Api\V1\StaffController;
use App\Http\Controllers\Api\V1\StorefrontController;
use App\Http\Controllers\Api\V1\TableVisitController;
use Illuminate\Support\Facades\Route;

Route::prefix('v1')->group(function (): void {
    Route::get('/health', function () {
        return response()->json([
            'status' => 'ok',
            'service' => 'fnb-system',
        ]);
    });

    Route::middleware('web')->group(function (): void {
        Route::get('/auth/csrf', [AuthController::class, 'csrf']);
        Route::post('/auth/login', [AuthController::class, 'login'])->middleware('throttle:5,1');
        Route::get('/customer/tables/{token}/catalog', [CustomerTableOrderController::class, 'catalog'])->middleware('throttle:customer-catalog');
        Route::get('/items/{menuItem}/image', [MenuItemController::class, 'image'])->middleware('throttle:menu-images');
        Route::post('/customer/tables/{token}/orders', [CustomerTableOrderController::class, 'store'])->middleware('throttle:customer-orders');
        Route::get('/customer/tables/{token}/orders/{orderKey}', [CustomerTableOrderController::class, 'status'])->middleware('throttle:customer-status');
        Route::get('/customer/chat/info', [CustomerChatController::class, 'info'])->middleware('throttle:customer-catalog');
        Route::get('/customer/store', [StorefrontController::class, 'show'])->middleware('throttle:customer-catalog');
        Route::get('/customer/store/logo', [StorefrontController::class, 'logo'])->middleware('throttle:menu-images');
        Route::post('/customer/chat', [CustomerChatController::class, 'send'])->middleware('throttle:customer-chat');

        Route::middleware('auth')->group(function (): void {
            Route::get('/auth/me', [AuthController::class, 'me']);
            Route::get('/business/branding', [BusinessProfileController::class, 'branding']);
            Route::get('/business/logo', [BusinessProfileController::class, 'logo']);
            Route::post('/auth/logout', [AuthController::class, 'logout']);
            Route::get('/service/catalog', [OrderController::class, 'catalog']);
            Route::post('/tables/{diningTable}/visit', [TableVisitController::class, 'open'])->middleware('can:place-orders');
            Route::delete('/tables/{diningTable}/visit', [TableVisitController::class, 'close'])->middleware('can:place-orders');
            Route::get('/table-visits/{tableVisit}/bill', [TableVisitController::class, 'bill'])->middleware('can:place-orders');
            Route::post('/table-visits/{tableVisit}/payment', [TableVisitController::class, 'pay'])->middleware('can:place-orders');
            Route::get('/orders', [OrderController::class, 'index']);
            Route::post('/orders', [OrderController::class, 'store']);
            Route::patch('/orders/{order}/status', [OrderController::class, 'updateStatus']);
            Route::patch('/orders/{order}/stations/{station}/status', [OrderController::class, 'updateStationStatus']);
            Route::get('/billing/orders', [BillingController::class, 'index']);
            Route::get('/billing/orders/{order}', [BillingController::class, 'show']);
            Route::post('/billing/orders/{order}/payment', [BillingController::class, 'pay']);
            Route::get('/business/payment-qr', [BusinessProfileController::class, 'paymentQr'])->middleware('can:place-orders');

            Route::middleware('can:place-orders')->group(function (): void {
                Route::get('/reservations', [ReservationController::class, 'index']);
                Route::post('/reservations', [ReservationController::class, 'store']);
                Route::patch('/reservations/{reservation}/status', [ReservationController::class, 'updateStatus']);
            });

            Route::middleware('can:manage-staff')->group(function (): void {
                Route::get('/staff', [StaffController::class, 'index']);
                Route::post('/staff', [StaffController::class, 'store']);
                Route::delete('/staff/{staff}', [StaffController::class, 'destroy']);
            });

            Route::middleware('can:manage-workspace')->group(function (): void {
                Route::get('/dashboard', [DashboardController::class, 'show']);
                Route::get('/business', [BusinessProfileController::class, 'show']);
                Route::put('/business', [BusinessProfileController::class, 'update']);
                Route::post('/business/logo', [BusinessProfileController::class, 'uploadLogo']);
                Route::delete('/business/logo', [BusinessProfileController::class, 'removeLogo']);
                Route::post('/business/payment-qr', [BusinessProfileController::class, 'uploadPaymentQr']);
                Route::delete('/business/payment-qr', [BusinessProfileController::class, 'removePaymentQr']);
                Route::get('/faqs/unanswered', [FaqEntryController::class, 'unanswered']);
                Route::apiResource('faqs', FaqEntryController::class)->except('show')
                    ->parameters(['faqs' => 'faqEntry']);
                Route::apiResource('categories', MenuCategoryController::class)
                    ->parameters(['categories' => 'menuCategory']);
                Route::apiResource('items', MenuItemController::class)
                    ->parameters(['items' => 'menuItem']);
                Route::post('/items/{menuItem}/image', [MenuItemController::class, 'uploadImage']);
                Route::delete('/items/{menuItem}/image', [MenuItemController::class, 'removeImage']);
                Route::apiResource('areas', FloorAreaController::class)
                    ->parameters(['areas' => 'floorArea']);
                Route::get('/layout', [FloorLayoutController::class, 'show']);
                Route::put('/layout', [FloorLayoutController::class, 'update']);
                Route::apiResource('tables', DiningTableController::class)
                    ->parameters(['tables' => 'diningTable']);
                Route::patch('/tables/{diningTable}/qr', [DiningTableController::class, 'updateQr']);
                Route::post('/tables/{diningTable}/qr/rotate', [DiningTableController::class, 'rotateQr']);
            });
        });
    });
});
