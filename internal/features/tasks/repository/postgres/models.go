package tasks_postgres_repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type taskQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type taskListModel struct {
	ID        int
	UserID    int
	CreatedAt time.Time
	UpdatedAt time.Time
}

const taskListSelect = `
	SELECT task_list_id, user_id, list_created_at, updated_at
	FROM chronos.task
`

func loadTaskList(ctx context.Context, queryer taskQueryer, id int) (domain.TaskList, error) {
	var model taskListModel
	if err := queryer.QueryRow(ctx, taskListSelect+` WHERE is_list_marker AND task_list_id = $1`, id).Scan(
		&model.ID,
		&model.UserID,
		&model.CreatedAt,
		&model.UpdatedAt,
	); err != nil {
		return domain.TaskList{}, fmt.Errorf("select task list: %w", err)
	}

	result := domain.TaskList{
		ID:     model.ID,
		UserID: model.UserID,
		Tasks:  make(map[string][]domain.TaskItem),
	}

	rows, err := queryer.Query(ctx, `
		SELECT id::text, to_char(scheduled_on, 'YYYY-MM-DD'), title, description, type,
		       completed, created_at, completed_at
		FROM chronos.task
		WHERE task_list_id = $1 AND NOT is_list_marker
		ORDER BY scheduled_on, position
	`, model.ID)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("select task items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			date        string
			task        domain.TaskItem
			completedAt pgtype.Timestamptz
		)
		if err := rows.Scan(
			&task.ID,
			&date,
			&task.Title,
			&task.Description,
			&task.Type,
			&task.Completed,
			&task.CreatedAt,
			&completedAt,
		); err != nil {
			return domain.TaskList{}, fmt.Errorf("scan task item: %w", err)
		}
		if completedAt.Valid {
			value := completedAt.Time
			task.CompletedAt = &value
		}
		result.Tasks[date] = append(result.Tasks[date], task)
	}
	if err := rows.Err(); err != nil {
		return domain.TaskList{}, fmt.Errorf("iterate task items: %w", err)
	}

	return result, nil
}

type taskItemState struct {
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
}
