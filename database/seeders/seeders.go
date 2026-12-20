package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	_, _, err = model.FirstOrCreate[models.User](ctx,
		db.Values{"email": "admin@example.com"},
		db.Values{
			"name":     "Administrator",
			"password": password,
			"role":     "admin",
		},
	)

	return err
}
