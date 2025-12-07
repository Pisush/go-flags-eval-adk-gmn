package main

import (
	"flag"
	"fmt"
	"go-flags-advisor-gmn/internal/report"
	"go-flags-advisor-gmn/internal/tasks"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type configuration struct {
	name string
	env  map[string]string
}

var allTasks = []tasks.Task{
	&tasks.CodeGeneratorTask{},
	&tasks.FileSearcherTask{},
	&tasks.RefactorerTask{},
	&tasks.ASTParserTask{},
}

func main() {
	taskName := flag.String("task", "", "Name of the task to run")
	flag.Parse()

	if *taskName != "" {
		runTask(*taskName)
		return
	}

	runOrchestrator()
}

func runTask(taskName string) {
	var taskToRun tasks.Task
	for _, t := range allTasks {
		if strings.EqualFold(t.Name(), taskName) {
			taskToRun = t
			break
		}
	}

	if taskToRun == nil {
		fmt.Printf("Unknown task: %s\n", taskName)
		os.Exit(1)
	}

	duration, err := taskToRun.Run()
	if err != nil {
		fmt.Printf("Error running task %s: %v\n", taskName, err)
		os.Exit(1)
	}
	fmt.Printf("%d", duration.Nanoseconds())
}

func runOrchestrator() {
	configs := []configuration{
		{name: "Default", env: map[string]string{}},
		{name: "GOMAXPROCS=1", env: map[string]string{"GOMAXPROCS": "1"}},
		{name: "GOMAXPROCS=2", env: map[string]string{"GOMAXPROCS": "2"}},
		{name: "GOMAXPROCS=4", env: map[string]string{"GOMAXPROCS": "4"}},
		{name: "GOMAXPROCS=8", env: map[string]string{"GOMAXPROCS": "8"}},
		{name: "GOMEMLIMIT=256MB", env: map[string]string{"GOMEMLIMIT": parseMemory("256MB")}},
		{name: "GOMEMLIMIT=512MB", env: map[string]string{"GOMEMLIMIT": parseMemory("512MB")}},
		{name: "GOMEMLIMIT=1GB", env: map[string]string{"GOMEMLIMIT": parseMemory("1GB")}},
		{name: "GOGC=50", env: map[string]string{"GOGC": "50"}},
		{name: "GOGC=200", env: map[string]string{"GOGC": "200"}},
		{name: "GOGC=off", env: map[string]string{"GOGC": "off"}},
		{name: "Constrained", env: map[string]string{"GOMAXPROCS": "1", "GOMEMLIMIT": parseMemory("256MB"), "GOGC": "50"}},
		{name: "Performance", env: map[string]string{"GOMAXPROCS": "8", "GOMEMLIMIT": parseMemory("1GB"), "GOGC": "200"}},
	}

	results := []report.Result{}

	for _, task := range allTasks {
		for _, config := range configs {
			fmt.Printf("Running task: %s with config: %s\n", task.Name(), config.name)
			duration, err := runBenchmark(task, config)
			if err != nil {
				fmt.Printf("Error running benchmark: %v\n", err)
				continue
			}
			results = append(results, report.Result{
				TaskName:   task.Name(),
				ConfigName: config.name,
				Duration:   duration,
			})
		}
	}

	report.GenerateReport(results)

}

func parseMemory(memStr string) string {
	memStr = strings.ToUpper(memStr)
	var multiplier int64
	switch {
	case strings.HasSuffix(memStr, "MB"):
		multiplier = 1024 * 1024
		memStr = strings.TrimSuffix(memStr, "MB")
	case strings.HasSuffix(memStr, "GB"):
		multiplier = 1024 * 1024 * 1024
		memStr = strings.TrimSuffix(memStr, "GB")
	default:
		return ""
	}

	val, err := strconv.ParseInt(memStr, 10, 64)
	if err != nil {
		return ""
	}

	return strconv.FormatInt(val*multiplier, 10)
}

func runBenchmark(task tasks.Task, config configuration) (time.Duration, error) {
	cmd := exec.Command("go", "run", "./cmd/advisor", "--task", task.Name())
	cmd.Env = os.Environ()
	for key, value := range config.env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("error running benchmark: %w\nOutput: %s", err, string(output))
	}

	nanos, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("error parsing duration: %w", err)
	}

	return time.Duration(nanos), nil
}
