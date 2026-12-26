package main

import (
	"errors"
	"fmt"
	"os/exec"
	"testing"
)

func TestExitCodePropagatesWrappedChildExit(t *testing.T) {
	err := exec.Command("sh", "-c", "exit 3").Run()
	if err == nil {
		t.Fatal("expected exit error")
	}
	// Mirror runner.RunWorkflow's wrapping of a failed foreground step.
	wrapped := fmt.Errorf("workflow %q stopped at step %d (%s): %w", "flow", 1, "step", err)
	if got := exitCode(wrapped); got != 3 {
		t.Fatalf("exitCode(wrapped) = %d, want 3", got)
	}
	if got := exitCode(errors.New("generic failure")); got != 1 {
		t.Fatalf("exitCode(generic) = %d, want 1", got)
	}
	// Killed by a signal has no positive exit code; fall back to 1.
	sigErr := exec.Command("sh", "-c", "kill -TERM $$").Run()
	if got := exitCode(sigErr); got != 1 {
		t.Fatalf("exitCode(signal) = %d, want 1", got)
	}
}
