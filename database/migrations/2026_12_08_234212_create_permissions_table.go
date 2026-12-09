package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(150).Unique()
		table.String("display_name").Length(150)
		table.String("module").Length(100).Index()
		table.Text("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
}
