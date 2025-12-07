package tasks

import "time"

// FileSearcherTask placeholder
type FileSearcherTask struct{}

// Name returns the name of the task.
func (t *FileSearcherTask) Name() string {
	return "File Searcher"
}

// Run placeholder for FileSearcherTask
func (t *FileSearcherTask) Run() (time.Duration, error) {
	start := time.Now()
	// Simulate file searching
	time.Sleep(150 * time.Millisecond)
	return time.Since(start), nil
}
