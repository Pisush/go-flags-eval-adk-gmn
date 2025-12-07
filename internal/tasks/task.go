package tasks

import "time"

// Task represents a benchmarkable agent task.
type Task interface {
	// Name returns the name of the task.
	Name() string
	// Run executes the task and returns its duration and any error.
	Run() (time.Duration, error)
}
