package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSnippetsTable(ctx context.Context) error {
	return schema.Create(ctx, "snippets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("content")
		table.String("tags").Default("")
		table.Timestamps()
		table.Index("user_id")
	})
}
