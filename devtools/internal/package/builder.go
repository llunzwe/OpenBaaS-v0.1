// Package packagebuilder creates chaincode Docker images and tarballs.
package packagebuilder

import (
	"fmt"
	"os"
	"os/exec"
)

// Run builds a chaincode package.
func Run(dir, label string) error {
	if label == "" {
		return fmt.Errorf("label is required")
	}

	fmt.Printf("→ Building chaincode package: %s\n", label)

	// Validate chaincode compiles
	fmt.Println("→ Validating compilation...")
	cmd := exec.Command("go", "build", "-o", "/dev/null", ".")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("chaincode compilation failed: %w", err)
	}

	// Build Docker image
	imageName := fmt.Sprintf("sovereign-baas/chaincode-%s", label)
	fmt.Printf("→ Building Docker image: %s\n", imageName)
	dockerCmd := exec.Command("docker", "build", "-t", imageName, ".")
	dockerCmd.Dir = dir
	dockerCmd.Stdout = os.Stdout
	dockerCmd.Stderr = os.Stderr
	if err := dockerCmd.Run(); err != nil {
		return fmt.Errorf("docker build failed: %w", err)
	}

	// Package as tarball for CLM
	tarball := fmt.Sprintf("%s.tar.gz", label)
	fmt.Printf("→ Creating package tarball: %s\n", tarball)
	pkgCmd := exec.Command("tar", "-czf", tarball, "-C", dir, ".")
	pkgCmd.Stderr = os.Stderr
	if err := pkgCmd.Run(); err != nil {
		return fmt.Errorf("tarball creation failed: %w", err)
	}

	fmt.Printf("✓ Package ready: %s (image: %s)\n", tarball, imageName)
	return nil
}
