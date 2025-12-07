package tasks

import "time"

// ASTParserTask placeholder
type ASTParserTask struct{}

// Name returns the name of the task.
func (t *ASTParserTask) Name() string {
	return "AST Parser"
}

// Run placeholder for ASTParserTask
func (t *ASTParserTask) Run() (time.Duration, error) {
	start := time.Now()
	// Simulate AST parsing
	time.Sleep(250 * time.Millisecond)
	return time.Since(start), nil
}
