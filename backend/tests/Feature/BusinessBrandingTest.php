<?php

namespace Tests\Feature;

use App\Models\BusinessProfile;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Tests\TestCase;

class BusinessBrandingTest extends TestCase
{
    use RefreshDatabase;

    public function test_staff_see_branding_and_managers_can_change_name_and_color(): void
    {
        $this->getJson('/api/v1/business/branding')->assertUnauthorized();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]))
            ->getJson('/api/v1/business/branding')->assertOk()
            ->assertJsonPath('data.name', 'F&B System')
            ->assertJsonPath('data.brand_color', '#173e31');

        $profile = BusinessProfile::factory()->create();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));
        $this->putJson('/api/v1/business', [
            'name' => 'Kopi Corner', 'phone' => null, 'address' => null,
            'currency' => 'MYR', 'service_mode' => 'both', 'brand_color' => '#2244AA',
        ])->assertOk()->assertJsonPath('data.brand_color', '#2244AA');
        $this->getJson('/api/v1/business/branding')->assertOk()
            ->assertJsonPath('data.name', 'Kopi Corner')
            ->assertJsonPath('data.brand_color', '#2244AA');
        $this->assertSame($profile->id, BusinessProfile::query()->firstOrFail()->id);

        $this->putJson('/api/v1/business', [
            'name' => 'Kopi Corner', 'currency' => 'MYR', 'service_mode' => 'both',
            'brand_color' => 'red',
        ])->assertUnprocessable()->assertJsonValidationErrors('brand_color');
    }

    public function test_logo_upload_replacement_and_removal_keep_files_private(): void
    {
        Storage::fake('local');
        BusinessProfile::factory()->create();
        $manager = User::factory()->create(['role' => User::ROLE_MANAGER]);
        $waiter = User::factory()->create(['role' => User::ROLE_WAITER]);

        $this->actingAs($waiter)->get('/api/v1/business/logo')->assertNotFound();
        $this->post('/api/v1/business/logo', ['logo' => UploadedFile::fake()->image('logo.png')])->assertForbidden();

        $this->actingAs($manager);
        $this->post('/api/v1/business/logo', ['logo' => UploadedFile::fake()->image('logo.png')])
            ->assertOk()->assertJsonPath('data.has_logo', true);
        $firstPath = BusinessProfile::query()->firstOrFail()->logo_path;
        Storage::disk('local')->assertExists($firstPath);
        $firstVersion = $this->getJson('/api/v1/business/branding')->json('data.logo_version');

        $this->post('/api/v1/business/logo', ['logo' => UploadedFile::fake()->image('new-logo.jpg')])
            ->assertOk();
        Storage::disk('local')->assertMissing($firstPath);
        $this->assertNotSame($firstVersion, $this->getJson('/api/v1/business/branding')->json('data.logo_version'));
        $this->actingAs($waiter)->get('/api/v1/business/logo')->assertOk()
            ->assertHeader('X-Content-Type-Options', 'nosniff');

        $this->actingAs($manager)->deleteJson('/api/v1/business/logo')->assertNoContent();
        $this->getJson('/api/v1/business/branding')->assertJsonPath('data.logo_version', null);
        $this->assertCount(0, Storage::disk('local')->allFiles('business-logos'));

        $this->get('/api/v1/business/logo')->assertNotFound();
    }
}
