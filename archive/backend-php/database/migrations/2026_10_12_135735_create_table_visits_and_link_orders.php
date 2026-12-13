<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Run the migrations.
     */
    public function up(): void
    {
        Schema::create('table_visits', function (Blueprint $table) {
            $table->id();
            $table->foreignId('dining_table_id')->constrained()->restrictOnDelete();
            $table->string('access_code', 6);
            $table->timestamp('closed_at')->nullable();
            $table->timestamps();
            $table->index(['dining_table_id', 'closed_at']);
        });

        Schema::table('dining_tables', function (Blueprint $table) {
            $table->foreignId('active_visit_id')->nullable()->constrained('table_visits')->nullOnDelete();
        });
        Schema::table('orders', function (Blueprint $table) {
            $table->foreignId('table_visit_id')->nullable()->constrained('table_visits')->nullOnDelete();
        });

        $tableIds = DB::table('orders')->where('order_type', 'dine_in')->whereNull('paid_at')
            ->whereNotNull('dining_table_id')->distinct()->pluck('dining_table_id');
        foreach ($tableIds as $tableId) {
            $visitId = DB::table('table_visits')->insertGetId([
                'dining_table_id' => $tableId,
                'access_code' => str_pad((string) random_int(0, 999999), 6, '0', STR_PAD_LEFT),
                'created_at' => now(),
                'updated_at' => now(),
            ]);
            DB::table('dining_tables')->where('id', $tableId)->update(['active_visit_id' => $visitId]);
            DB::table('orders')->where('dining_table_id', $tableId)->where('order_type', 'dine_in')
                ->whereNull('paid_at')->update(['table_visit_id' => $visitId]);
        }
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::table('orders', function (Blueprint $table) {
            $table->dropConstrainedForeignId('table_visit_id');
        });
        Schema::table('dining_tables', function (Blueprint $table) {
            $table->dropConstrainedForeignId('active_visit_id');
        });
        Schema::dropIfExists('table_visits');
    }
};
