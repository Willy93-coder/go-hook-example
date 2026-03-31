package main

import "fmt"

type Runner struct {
	Task string
	Run func() error
	PreRun func() error
}

func (r *Runner) RunnerOrchestrator() error {
	if r.PreRun != nil {
		if err := r.PreRun(); err != nil {
			return fmt.Errorf("Error calling PreRun: %w", err)
		}
	}

	if r.Run != nil {
		if err := r.Run(); err != nil {
			return fmt.Errorf("Error calling Run: %w", err)
		}
	}
	
	return nil
}