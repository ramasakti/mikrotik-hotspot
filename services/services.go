package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/mikrotik"
)

type Services struct {
	MikroTik *mikrotik.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		MikroTik: mikrotik.NewClient(
			env.String("MIKROTIK_BASE_URL"),
			env.String("MIKROTIK_USER"),
			env.String("MIKROTIK_PASS"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
