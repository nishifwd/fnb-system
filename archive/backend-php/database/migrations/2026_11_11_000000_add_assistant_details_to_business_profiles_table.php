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
        Schema::table('business_profiles', function (Blueprint $table) {
            $table->string('timezone', 64)->default('Asia/Kuala_Lumpur');
            $table->json('opening_hours')->nullable();
            $table->string('halal_status', 32)->default('not_stated');
            $table->text('halal_note')->nullable();
            $table->text('about')->nullable();
        });
    }

    /**
     * Reverse the migrations.
     */
    public function down(): void
    {
        Schema::table('business_profiles', function (Blueprint $table) {
            $table->dropColumn(['timezone', 'opening_hours', 'halal_status', 'halal_note', 'about']);
        });
    }
};
