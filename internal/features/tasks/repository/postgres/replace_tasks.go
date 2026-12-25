package tasks_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	statistics_postgres_repository "github.com/Planshger/chronos-backend/internal/features/statistics/repository/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *TasksRepository) ReplaceTasks(
	ctx context.Context,
	id int,
	tasks domain.TaskList,
) (domain.TaskList, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("begin replace tasks transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var ownerID int
	err = tx.QueryRow(ctx, `
		SELECT user_id
		FROM chronos.task
		WHERE task_list_id = $1 AND is_list_marker
		FOR UPDATE
	`, id).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.TaskList{}, fmt.Errorf("task list with id=%d not found: %w", id, core_errors.ErrNotFound)
		}
		return domain.TaskList{}, fmt.Errorf("select task list owner: %w", err)
	}
	if ownerID != tasks.UserID {
		return domain.TaskList{}, fmt.Errorf("task list with id=%d not found: %w", id, core_errors.ErrNotFound)
	}

	states, err := loadTaskItemStates(ctx, tx, id)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("load existing task states: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM chronos.task
		WHERE task_list_id = $1 AND NOT is_list_marker
	`, id); err != nil {
		return domain.TaskList{}, fmt.Errorf("delete existing task items: %w", err)
	}

	for date, dayTasks := range tasks.Tasks {
		scheduledOn, err := parseTaskDate(date)
		if err != nil {
			return domain.TaskList{}, err
		}
		for position, task := range dayTasks {
			taskID, err := uuid.Parse(task.ID)
			if err != nil {
				return domain.TaskList{}, fmt.Errorf("parse task id %q: %w", task.ID, err)
			}

			state, exists := states[taskID]
			var insertErr error
			if exists {
				completed := state.Completed
				completedAt := state.CompletedAt
				if task.CompletedProvided {
					completed = task.Completed
					if !completed || !state.Completed {
						completedAt = nil
					}
				}
				_, insertErr = tx.Exec(ctx, `
					INSERT INTO chronos.task
					    (task_list_id, id, user_id, scheduled_on, position, title, description, type,
					     completed, created_at, completed_at, is_list_marker)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
					        CASE WHEN $9 THEN COALESCE($11, GREATEST(now(), $10)) ELSE NULL END, false)
				`, id, taskID, ownerID, scheduledOn, position, task.Title, task.Description, task.Type,
					completed, state.CreatedAt, completedAt)
			} else {
				_, insertErr = tx.Exec(ctx, `
					INSERT INTO chronos.task
					    (task_list_id, id, user_id, scheduled_on, position, title, description, type,
					     completed, created_at, completed_at, is_list_marker)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(),
					        CASE WHEN $9 THEN now() END, false)
				`, id, taskID, ownerID, scheduledOn, position, task.Title, task.Description, task.Type,
					task.CompletedProvided && task.Completed)
			}
			if insertErr != nil {
				var postgresError *pgconn.PgError
				if errors.As(insertErr, &postgresError) && postgresError.Code == "23505" {
					return domain.TaskList{}, fmt.Errorf("task id %q already exists: %w", task.ID, core_errors.ErrConflict)
				}
				return domain.TaskList{}, fmt.Errorf("replace task id %q: %w", task.ID, insertErr)
			}
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE chronos.task
		SET updated_at = now()
		WHERE task_list_id = $1 AND is_list_marker
	`, id); err != nil {
		return domain.TaskList{}, fmt.Errorf("update task list timestamp: %w", err)
	}
	if err := statistics_postgres_repository.SyncUserStatistics(ctx, tx, ownerID); err != nil {
		return domain.TaskList{}, err
	}

	result, err := loadTaskList(ctx, tx, id)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("load replaced task list: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.TaskList{}, fmt.Errorf("commit replace tasks transaction: %w", err)
	}

	return result, nil
}

func loadTaskItemStates(ctx context.Context, tx pgx.Tx, taskListID int) (map[uuid.UUID]taskItemState, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, completed, created_at, completed_at
		FROM chronos.task
		WHERE task_list_id = $1 AND NOT is_list_marker
	`, taskListID)
	if err != nil {
		return nil, fmt.Errorf("select task item states: %w", err)
	}
	defer rows.Close()

	states := make(map[uuid.UUID]taskItemState)
	for rows.Next() {
		var (
			id          uuid.UUID
			state       taskItemState
			completedAt pgtype.Timestamptz
		)
		if err := rows.Scan(&id, &state.Completed, &state.CreatedAt, &completedAt); err != nil {
			return nil, fmt.Errorf("scan task item state: %w", err)
		}
		if completedAt.Valid {
			value := completedAt.Time
			state.CompletedAt = &value
		}
		states[id] = state
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task item states: %w", err)
	}

	return states, nil
}

func parseTaskDate(date string) (time.Time, error) {
	scheduledOn, err := time.Parse("2006-01-02", date)
	if err != nil || scheduledOn.Format("2006-01-02") != date {
		return time.Time{}, fmt.Errorf("invalid task date %q: %w", date, core_errors.ErrInvalidArgument)
	}
	return scheduledOn, nil
}
