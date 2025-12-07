package report

import (
	"fmt"
	"go-flags-advisor-gmn/internal/tasks"
	"time"
)

// Result holds the outcome of a single benchmark run.
type Result struct {
	TaskName   string
	ConfigName string
	Duration   time.Duration
}

func GenerateReport(results []Result) {
	fmt.Println("\n# Benchmark Report")
	generateExecutiveSummary(results)
	generateTaskAnalysis(results)
	generateRecommendations()
	generateCompleteDataTable(results)
}

func generateExecutiveSummary(results []Result) {
	fmt.Println("\n## Executive Summary\n")

	if len(results) == 0 {
		fmt.Println("No benchmark results found.")
		return
	}

	fastest := results[0]
	slowest := results[0]

	for _, r := range results {
		if r.Duration < fastest.Duration {
			fastest = r
		}
		if r.Duration > slowest.Duration {
			slowest = r
		}
	}

	fmt.Printf("- **Total Benchmarks:** %d\n", len(results))
	fmt.Printf("- **Overall Fastest:** Task '%s' with configuration '%s' (%s)\n", fastest.TaskName, fastest.ConfigName, fastest.Duration)
	fmt.Printf("- **Overall Slowest:** Task '%s' with configuration '%s' (%s)\n", slowest.TaskName, slowest.ConfigName, slowest.Duration)
}
func generateRecommendations() {
	fmt.Println("\n## Recommendations\n")
	fmt.Println("- **For CPU-bound tasks (e.g., Code Generator, AST Parser):**")
	fmt.Println("  - Consider increasing `GOMAXPROCS` to match the number of available CPU cores.")
	fmt.Println("  - `GOMEMLIMIT` and `GOGC` are less likely to have a significant impact.")
	fmt.Println("- **For memory-intensive tasks (e.g., AST Parser):**")
	fmt.Println("  - `GOMEMLIMIT` can be crucial to prevent out-of-memory errors.")
	fmt.Println("  - A lower `GOGC` value (e.g., 50) can lead to more frequent but shorter GC pauses, potentially improving latency.")
	fmt.Println("- **General Guidance:**")
	fmt.Println("  - Always benchmark your specific application with realistic workloads.")
	fmt.Println("  - The 'Default' configuration is often a good starting point.")
	fmt.Println("  - For containerized environments, the 'Constrained' configuration can be a useful baseline.")
}

func generateTaskAnalysis(results []Result) {
	fmt.Println("\n## Task Analysis\n")
	fmt.Println("Best configuration per task:")
	fmt.Println("\n| Task | Best Configuration | Duration |")
	fmt.Println("|---|---|---|")

	// Group results by task
	resultsByTask := make(map[string][]Result)
	for _, res := range results {
		resultsByTask[res.TaskName] = append(resultsByTask[res.TaskName], res)
	}

	tasks := []string{
		(&tasks.CodeGeneratorTask{}).Name(),
		(&tasks.FileSearcherTask{}).Name(),
		(&tasks.RefactorerTask{}).Name(),
		(&tasks.ASTParserTask{}).Name(),
	}

	for _, taskName := range tasks {
		bestResult := Result{Duration: time.Hour} // Initialize with a large duration
		for _, result := range resultsByTask[taskName] {
			if result.Duration < bestResult.Duration {
				bestResult = result
			}
		}
		fmt.Printf("| %s | %s | %s |\n", bestResult.TaskName, bestResult.ConfigName, bestResult.Duration)
	}
}

func generateCompleteDataTable(results []Result) {
	fmt.Println("\n## Complete Data\n")
	fmt.Println("| Task | Configuration | Duration |")
	fmt.Println("|---|---|---|")

	// Group results by task
	resultsByTask := make(map[string][]Result)
	for _, res := range results {
		resultsByTask[res.TaskName] = append(resultsByTask[res.TaskName], res)
	}

	tasks := []string{
		(&tasks.CodeGeneratorTask{}).Name(),
		(&tasks.FileSearcherTask{}).Name(),
		(&tasks.RefactorerTask{}).Name(),
		(&tasks.ASTParserTask{}).Name(),
	}

	for _, taskName := range tasks {
		for _, result := range resultsByTask[taskName] {
			fmt.Printf("| %s | %s | %s |\n", result.TaskName, result.ConfigName, result.Duration)
		}
	}
}