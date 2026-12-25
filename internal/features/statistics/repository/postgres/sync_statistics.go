package statistics_postgres_repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SyncUserStatistics(ctx context.Context, tx pgx.Tx, userID int) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO chronos.statistics (user_id, type, total_tasks, completed_tasks)
		SELECT $1, activity_types.type, count(task.id)::integer,
		       count(task.id) FILTER (WHERE task.completed)::integer
		FROM (VALUES ('задача'::varchar(20)), ('встреча'::varchar(20))) AS activity_types(type)
		LEFT JOIN chronos.task AS task
		       ON task.user_id = $1
		      AND NOT task.is_list_marker
		      AND task.type = activity_types.type
		GROUP BY activity_types.type
		ON CONFLICT (user_id, type) DO UPDATE
		SET total_tasks = EXCLUDED.total_tasks,
		    completed_tasks = EXCLUDED.completed_tasks
	`, userID); err != nil {
		return fmt.Errorf("synchronize statistics for user_id=%d: %w", userID, err)
	}

	return nil
}
