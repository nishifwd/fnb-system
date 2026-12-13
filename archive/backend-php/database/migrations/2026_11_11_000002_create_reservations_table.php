<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    /**
     * Run the migrations.
     */
    public function up(): void
    {
        Schema::create('reservations', function (Blueprint $table) {
            $table->id();
            $table->string('reference', 8)->unique();
            $table->string('customer_name');
            $table->string('phone', 30);
            $table->unsignedTinyInteger('party_size');
            $table->timestamp('starts_at');
            $table->timestamp('ends_at');
            $table->foreignId('dining_table_id')->nullable()->constrained()->nullOnDelete();
            $table->string('status', 16)->default('confirmed');
            $table->text('note')->nullable();
            $table->string('source', 16)->default('staff');
            $table->timestamps();
            $table->index(['starts_at', 'status']);
        });
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::dropIfExists('reservations');
    }
};
