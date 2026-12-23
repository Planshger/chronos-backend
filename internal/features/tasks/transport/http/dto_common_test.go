package tasks_transport_http

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Planshger/chronos-backend/internal/core/domain"
)

func TestTaskListDTOIncludesLifecycleFields(t *testing.T) {
	createdAt := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	completedAt := createdAt.Add(time.Hour)
	taskList := domain.TaskList{
		ID:     2,
		UserID: 4,
		Tasks: map[string][]domain.TaskItem{
			"2026-11-14": {{
				ID:          "c2bedf2d-25ba-4f4c-a1a1-3f6f36df7e51",
				Title:       "fgfgf",
				Description: "asd",
				Type:        "задача",
				Completed:   true,
				CreatedAt:   createdAt,
				CompletedAt: &completedAt,
			}},
		},
	}

	body, err := json.Marshal(taskListDTOFromDomain(taskList))
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	var response map[string]json.RawMessage
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	var tasks map[string][]map[string]json.RawMessage
	if err := json.Unmarshal(response["tasks"], &tasks); err != nil {
		t.Fatalf("unmarshal tasks: %v", err)
	}

	for _, field := range []string{"completed", "created_at", "completed_at"} {
		if _, ok := tasks["2026-11-14"][0][field]; !ok {
			t.Errorf("task response is missing %q", field)
		}
	}
	if string(tasks["2026-11-14"][0]["completed"]) != "true" {
		t.Errorf("completed = %s, want true", tasks["2026-11-14"][0]["completed"])
	}
}
