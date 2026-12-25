package domain

type UserStatistics struct {
	ID             int
	UserID         int
	Type           string
	TotalTasks     int
	CompletedTasks int
}
