package models

import (
	"context"
	"time"
)

// Scheduler defines the contract for a centralized task scheduler.
// It decouples the "when" (interval) from the "what" (execution),
// allowing for optimization strategies like bucketed ticking and worker pools.
type Scheduler interface {
	// Register schedules a task to be executed periodically.
	// id: Unique identifier for the task (e.g., widget ID).
	// interval: How often the task should run.
	// task: The function to execute.
	// immediate: If true, the task is queued for execution immediately.
	Register(id string, interval time.Duration, task func(context.Context) error, immediate bool) error

	// Unregister removes a task from the scheduler.
	Unregister(id string)

	// UpdateInterval changes the interval for an existing task.
	UpdateInterval(id string, newInterval time.Duration) error

	// SetLocked locks/unlocks the scheduler, preventing scheduled updates.
	SetLocked(locked bool)
}
