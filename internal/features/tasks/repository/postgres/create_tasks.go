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
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *TasksRepository) CreateTasks(ctx context.Context, tasks domain.TaskList) (domain.TaskList, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("begin create tasks transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `SELECT nextval('chronos.task_list_id_seq')`).Scan(&tasks.ID)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("generate task list id: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO chronos.task (task_list_id, user_id, list_created_at, updated_at, is_list_marker)
		VALUES ($1, $2, now(), now(), true)
	`, tasks.ID, tasks.UserID); err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			return domain.TaskList{}, fmt.Errorf("task list for user_id=%d already exists: %w", tasks.UserID, core_errors.ErrConflict)
		}
		return domain.TaskList{}, fmt.Errorf("insert task list marker: %w", err)
	}

	if err := insertTaskItems(ctx, tx, tasks.ID, tasks.UserID, tasks.Tasks); err != nil {
		return domain.TaskList{}, fmt.Errorf("insert task items: %w", err)
	}
	if err := statistics_postgres_repository.SyncUserStatistics(ctx, tx, tasks.UserID); err != nil {
		return domain.TaskList{}, err
	}

	result, err := loadTaskList(ctx, tx, tasks.ID)
	if err != nil {
		return domain.TaskList{}, fmt.Errorf("load created task list: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.TaskList{}, fmt.Errorf("commit create tasks transaction: %w", err)
	}

	return result, nil
}

func insertTaskItems(
	ctx context.Context,
	tx interface {
		Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	},
	taskListID int,
	userID int,
	tasks map[string][]domain.TaskItem,
) error {
	for date, dayTasks := range tasks {
		scheduledOn, err := time.Parse("2006-01-02", date)
		if err != nil {
			return fmt.Errorf("parse task date %q: %w", date, err)
		}
		for position, task := range dayTasks {
			taskID, err := uuid.Parse(task.ID)
			if err != nil {
				return fmt.Errorf("parse task id %q: %w", task.ID, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO chronos.task
				    (task_list_id, id, user_id, scheduled_on, position, title, description, type,
				     completed, created_at, completed_at, is_list_marker)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(),
				        CASE WHEN $9 THEN now() END, false)
			`, taskListID, taskID, userID, scheduledOn, position, task.Title, task.Description, task.Type,
				task.CompletedProvided && task.Completed); err != nil {
				var postgresError *pgconn.PgError
				if errors.As(err, &postgresError) && postgresError.Code == "23505" {
					return fmt.Errorf("task id %q already exists: %w", task.ID, core_errors.ErrConflict)
				}
				return fmt.Errorf("insert task id %q: %w", task.ID, err)
			}
		}
	}

	return nil
}
