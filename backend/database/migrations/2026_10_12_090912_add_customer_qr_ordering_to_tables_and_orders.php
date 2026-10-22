<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;
use Illuminate\Support\Str;

return new class extends Migration
{
    /**
     * Run the migrations.
     */
    public function up(): void
    {
        Schema::table('dining_tables', function (Blueprint $table) {
            $table->string('qr_token', 64)->nullable()->unique();
            $table->boolean('qr_enabled')->default(true);
        });

        DB::table('dining_tables')->select('id')->orderBy('id')->chunkById(100, function ($tables): void {
            foreach ($tables as $table) {
                DB::table('dining_tables')->where('id', $table->id)->update(['qr_token' => Str::random(64)]);
            }
        });

        Schema::table('orders', function (Blueprint $table) {
            $table->string('source')->default('staff');
            $table->uuid('public_order_key')->nullable()->unique();
        });
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::table('orders', function (Blueprint $table) {
            $table->dropUnique(['public_order_key']);
            $table->dropColumn(['source', 'public_order_key']);
        });
        Schema::table('dining_tables', function (Blueprint $table) {
            $table->dropUnique(['qr_token']);
            $table->dropColumn(['qr_token', 'qr_enabled']);
        });
    }
};
