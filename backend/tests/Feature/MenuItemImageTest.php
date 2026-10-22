<?php

namespace Tests\Feature;

use App\Models\DiningTable;
use App\Models\MenuItem;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Tests\TestCase;

class MenuItemImageTest extends TestCase
{
    use RefreshDatabase;

    public function test_manager_can_upload_replace_and_remove_a_customer_visible_menu_image(): void
    {
        Storage::fake('local');
        $item = MenuItem::factory()->create(['name' => 'Latte']);
        $table = DiningTable::factory()->create();
        $this->get('/api/v1/items/'.$item->id.'/image')->assertNotFound();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));
        $first = $this->post('/api/v1/items/'.$item->id.'/image', [
            'image' => UploadedFile::fake()->image('latte.png'),
        ])->assertOk()->json('data.image_url');
        $firstPath = $item->refresh()->image_path;
        Storage::disk('local')->assertExists($firstPath);
        $this->get($first)->assertOk();
        $this->getJson('/api/v1/customer/tables/'.$table->qr_token.'/catalog')
            ->assertOk()->assertJsonPath('data.menu.0.image_url', $first);

        $second = $this->post('/api/v1/items/'.$item->id.'/image', [
            'image' => UploadedFile::fake()->image('new-latte.jpg'),
        ])->assertOk()->json('data.image_url');
        $this->assertNotSame($first, $second);
        Storage::disk('local')->assertMissing($firstPath);
        Storage::disk('local')->assertExists($item->refresh()->image_path);

        $this->deleteJson('/api/v1/items/'.$item->id.'/image')->assertNoContent();
        $this->get('/api/v1/items/'.$item->id.'/image')->assertNotFound();
        $this->getJson('/api/v1/customer/tables/'.$table->qr_token.'/catalog')
            ->assertJsonPath('data.menu.0.image_url', null);
    }

    public function test_only_managers_can_change_menu_images_and_uploads_are_validated(): void
    {
        Storage::fake('local');
        $item = MenuItem::factory()->create();
        $url = '/api/v1/items/'.$item->id.'/image';

        $this->withHeader('Accept', 'application/json')
            ->post($url, ['image' => UploadedFile::fake()->image('item.png')])->assertUnauthorized();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_WAITER]));
        $this->post($url, ['image' => UploadedFile::fake()->image('item.png')])->assertForbidden();
        $this->deleteJson($url)->assertForbidden();

        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));
        $this->post($url, ['image' => UploadedFile::fake()->create('item.svg', 1, 'image/svg+xml')])
            ->assertUnprocessable()->assertJsonValidationErrors('image');
        $this->post($url, ['image' => UploadedFile::fake()->image('item.png')->size(2049)])
            ->assertUnprocessable()->assertJsonValidationErrors('image');
        $this->assertNull($item->refresh()->image_path);
    }

    public function test_deleting_an_item_removes_its_image(): void
    {
        Storage::fake('local');
        $item = MenuItem::factory()->create();
        $this->actingAs(User::factory()->create(['role' => User::ROLE_MANAGER]));
        $this->post('/api/v1/items/'.$item->id.'/image', [
            'image' => UploadedFile::fake()->image('item.png'),
        ])->assertOk();
        $path = $item->refresh()->image_path;

        $this->deleteJson('/api/v1/items/'.$item->id)->assertNoContent();
        Storage::disk('local')->assertMissing($path);
    }
}
