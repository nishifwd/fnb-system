<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('order_items', function (Blueprint $table): void {
            $table->boolean('is_drink')->default(false);
            $table->string('status')->default('placed');
        });

        DB::table('order_items')->whereNotNull('menu_item_id')->update([
            'is_drink' => DB::raw('(select is_drink from menu_items where menu_items.id = order_items.menu_item_id)'),
        ]);
        DB::table('order_items')->whereNull('menu_item_id')->whereNotNull('preparation')->update(['is_drink' => true]);
        DB::table('order_items')->update([
            'status' => DB::raw('(select status from orders where orders.id = order_items.order_id)'),
        ]);
    }

    public function down(): void
    {
        Schema::table('order_items', function (Blueprint $table): void {
            $table->dropColumn(['is_drink', 'status']);
        });
    }
};
