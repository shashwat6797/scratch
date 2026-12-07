package migrations

import (
	"context"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addUUIDToUsersAndSnippets(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("uuid").Nullable().Unique()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "snippets", func(table *schema.Blueprint) {
		table.String("uuid").Nullable().Unique()
	}); err != nil {
		return err
	}

	for _, tbl := range []string{"users", "snippets"} {
		ids, err := db.Select[int64](ctx, "SELECT id FROM "+tbl+" WHERE uuid IS NULL")
		if err != nil {
			return err
		}

		for _, id := range ids {
			u, err := uuid.NewV7()
			if err != nil {
				return err
			}
			if _, err := db.Exec(ctx, "UPDATE "+tbl+" SET uuid = $1 WHERE id = $2", u.String(), id); err != nil {
				return err
			}
		}
	}

	return nil
}
