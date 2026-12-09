package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()

		table.String("actor_name").Nullable()
		table.String("event").Length(100)
		table.String("module").Length(100)
		table.String("entity_type").Length(100).Nullable()
		table.String("entity_id").Length(100).Nullable()
		table.Text("description").Nullable()
		table.JSON("old_values").Nullable()
		table.JSON("new_values").Nullable()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.String("request_id").Length(100).Nullable()
		table.String("method").Length(10).Nullable()
		table.Text("url").Nullable()
		table.Integer("status_code").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("user_id", "created_at")
		table.Index("module", "created_at")
		table.Index("event", "created_at")
		table.Index("entity_type", "entity_id")
		table.Index("request_id")
		table.Index("created_at")
	})
}
