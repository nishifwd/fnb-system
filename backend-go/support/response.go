package support

import "go.laravel.com/web"

// Data wraps a value the way Laravel's JsonResource does, as {"data": ...}.
func Data(value any) *web.Response {
	return web.JSON(map[string]any{"data": value})
}

func DataCreated(value any) *web.Response {
	return web.Created(map[string]any{"data": value})
}
