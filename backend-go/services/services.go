package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Ollama  Ollama
	Billplz Billplz
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Ollama:  newOllama(env),
		Billplz: newBillplz(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
