package tasks

import "time"

// RefactorerTask placeholder
type RefactorerTask struct{}

// Name returns the name of the task.
func (t *RefactorerTask) Name() string {
	return "Refactorer"
}

// Run placeholder for RefactorerTask
func (t *RefactorerTask) Run() (time.Duration, error) {
	start := time.Now()
	// Simulate refactoring
	time.Sleep(200 * time.Millisecond)
	return time.Since(start), nil
}
