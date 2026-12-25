package domain

import (
	"fmt"
	"time"
	"unicode/utf8"

	core_errors "github.com/Planshger/chronos-backend/internal/core/errors"
	"github.com/google/uuid"
)

type TaskItem struct {
	ID                string
	Title             string
	Description       string
	Type              string
	Completed         bool
	CompletedProvided bool
	CreatedAt         time.Time
	CompletedAt       *time.Time
}

type TaskList struct {
	ID     int
	UserID int
	Tasks  map[string][]TaskItem
}

func (t TaskList) Validate() error {
	if t.UserID < 1 {
		return fmt.Errorf("task user_id must be positive: %w", core_errors.ErrInvalidArgument)
	}

	seenIDs := make(map[string]struct{})
	for date, tasks := range t.Tasks {
		parsedDate, err := time.Parse("2006-01-02", date)
		if err != nil || parsedDate.Format("2006-01-02") != date {
			return fmt.Errorf("task date %q must use YYYY-MM-DD format: %w", date, core_errors.ErrInvalidArgument)
		}

		for _, task := range tasks {
			if err := task.Validate(); err != nil {
				return err
			}

			if _, exists := seenIDs[task.ID]; exists {
				return fmt.Errorf("duplicate task id %q: %w", task.ID, core_errors.ErrInvalidArgument)
			}
			seenIDs[task.ID] = struct{}{}
		}
	}

	return nil
}

func (t TaskItem) Validate() error {
	if _, err := uuid.Parse(t.ID); err != nil {
		return fmt.Errorf("task id must be a UUID: %w", core_errors.ErrInvalidArgument)
	}

	titleLength := utf8.RuneCountInString(t.Title)
	if titleLength < 1 || titleLength > 100 {
		return fmt.Errorf("task title length must be between 1 and 100: %w", core_errors.ErrInvalidArgument)
	}

	descriptionLength := utf8.RuneCountInString(t.Description)
	if descriptionLength > 1000 {
		return fmt.Errorf("task description length must not exceed 1000: %w", core_errors.ErrInvalidArgument)
	}

	if t.Type != "задача" && t.Type != "встреча" {
		return fmt.Errorf("task type must be 'задача' or 'встреча': %w", core_errors.ErrInvalidArgument)
	}

	if t.Completed {
		if (t.CompletedAt == nil && !t.CompletedProvided) ||
			(t.CompletedAt != nil && t.CompletedAt.Before(t.CreatedAt)) {
			return fmt.Errorf("completed task must have completed_at not before created_at: %w", core_errors.ErrInvalidArgument)
		}
	} else if t.CompletedAt != nil {
		return fmt.Errorf("incomplete task cannot have completed_at: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
