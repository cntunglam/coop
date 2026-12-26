// Command coop runs your saved scripts, presets, and workflows.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/cntunglam/coop/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "coop:", err)
		os.Exit(exitCode(err))
	}
}

// exitCode returns the process exit status for err: the child's own exit code
// when err wraps one (a failed foreground script or workflow step), else 1.
func exitCode(err error) int {
	var ec interface{ ExitCode() int }
	if errors.As(err, &ec) {
		if code := ec.ExitCode(); code > 0 {
			return code
		}
	}
	return 1
}
