package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHotspotUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "hotspot_users", func(table *schema.Blueprint) {
		table.ID()
		table.String("mikrotik_id").Nullable().Unique()
		table.String("name").Unique()
		table.String("password_hash")
		table.Enum("profile", "siswa", "guru", "admin")
		table.Boolean("disabled").Default(false)
		table.Timestamps()
	})
}
