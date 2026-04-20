// Package initscaffold provides chaincode project scaffolding from templates.
package initscaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// TemplateMeta describes an available chaincode template.
type TemplateMeta struct {
	Name        string
	Description string
	Category    string
}

// AvailableTemplates returns the list of built-in templates.
func AvailableTemplates() []TemplateMeta {
	return []TemplateMeta{
		{Name: "agricultural-provenance", Description: "Farm-to-export tracking for coffee, tea, tobacco", Category: "agriculture"},
		{Name: "supply-chain-invoice", Description: "Purchase orders, delivery notes, and invoices", Category: "logistics"},
		{Name: "mobile-money-reconciliation", Description: "Transaction matching for mobile money providers", Category: "fintech"},
		{Name: "property-land-registry", Description: "Title deeds and property transfer records", Category: "government"},
		{Name: "educational-credentials", Description: "Academic certificates and transcript verification", Category: "education"},
		{Name: "healthcare-patient-record", Description: "Medical records with consent management", Category: "healthcare"},
	}
}

// templatesBasePath is the filesystem path to the templates directory.
// In production builds, this should be resolved from the module root or embedded.
var templatesBasePath = filepath.Join("devtools", "templates")

// Run scaffolds a new chaincode project from a template.
func Run(templateName, projectName, targetDir string) error {
	valid := false
	for _, t := range AvailableTemplates() {
		if t.Name == templateName {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("unknown template %q; available: %s", templateName, listTemplateNames())
	}

	if projectName == "" {
		return fmt.Errorf("project name is required")
	}

	srcDir := filepath.Join(templatesBasePath, templateName)
	dstDir := filepath.Join(targetDir, projectName)

	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("read template %q: %w", templateName, err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(srcDir, entry.Name())
		dstPath := filepath.Join(dstDir, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath, projectName); err != nil {
				return err
			}
			continue
		}

		if err := copyFile(srcPath, dstPath, projectName); err != nil {
			return err
		}
	}

	fmt.Printf("✓ Scaffolded %s from template %s\n", projectName, templateName)
	fmt.Printf("  cd %s && baas-devtool test\n", projectName)
	return nil
}

func copyFile(srcPath, dstPath, projectName string) error {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", srcPath, err)
	}

	// Simple template substitution for {{.ProjectName}}
	tmpl, err := template.New("file").Parse(string(data))
	if err != nil {
		// Not a template file, copy as-is
		return writeFile(dstPath, data)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, map[string]string{"ProjectName": projectName}); err != nil {
		return fmt.Errorf("execute template %s: %w", srcPath, err)
	}
	return writeFile(dstPath, []byte(buf.String()))
}

func copyDir(srcPath, dstPath, projectName string) error {
	entries, err := os.ReadDir(srcPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dstPath, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		sp := filepath.Join(srcPath, entry.Name())
		dp := filepath.Join(dstPath, entry.Name())
		if entry.IsDir() {
			if err := copyDir(sp, dp, projectName); err != nil {
				return err
			}
		} else {
			if err := copyFile(sp, dp, projectName); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	perm := os.FileMode(0644)
	// Set execute permission for Go main package files or entrypoint scripts
	if strings.HasSuffix(path, ".go") && strings.Contains(string(data), "package main") {
		perm = 0755
	}
	return os.WriteFile(path, data, perm)
}

func listTemplateNames() string {
	var names []string
	for _, t := range AvailableTemplates() {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}
