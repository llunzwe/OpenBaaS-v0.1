// Package testrunner executes chaincode unit tests.
package testrunner

import (
	"fmt"
	"os"
	"os/exec"
)

// Run executes 'go test ./...' in the specified directory.
func Run(dir string) error {
	fmt.Println("→ Running chaincode tests...")
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tests failed: %w", err)
	}
	fmt.Println("✓ All tests passed")
	return nil
}
