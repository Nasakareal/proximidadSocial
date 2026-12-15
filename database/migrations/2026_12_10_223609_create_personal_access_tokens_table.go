package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(150)
		table.String("token").Length(64).Unique()
		table.String("device_id").Length(150)
		table.String("platform").Length(20)
		table.String("app_version").Length(30).Nullable()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Index()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "device_id")
		table.Index("user_id", "revoked_at")
	})
}
