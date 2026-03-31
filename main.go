package main

import "fmt"

func main() {
	runner := Runner{
		Task: "Example Task",
	}

	runner.Run = func() error {
		fmt.Printf("running task: %s\n", runner.Task)
		return nil
	}

	if err := runner.RunnerOrchestrator(); err != nil {
		// Handle error
		fmt.Printf("Error running task: %v\n", err)
	}
}