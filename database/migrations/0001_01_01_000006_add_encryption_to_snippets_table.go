package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEncryptionToSnippetsTable(ctx context.Context) error {
	return schema.Alter(ctx, "snippets", func(table *schema.Blueprint) {
		table.Boolean("encrypted").Default(false)
		table.Text("search_index").Nullable()
	})
}
