// baas-devtool is the Sovereign BaaS Developer Toolkit CLI.
//
// It provides commands to scaffold, test, package, and deploy Hyperledger Fabric
// chaincode for Zimbabwean industrial applications.
//
// Usage:
//
//	baas-devtool init --template agricultural-provenance --name coffee-tracker
//	baas-devtool test
//	baas-devtool package --label coffee-tracker-v1.0
//	baas-devtool deploy --channel ecocash-channel --package coffee-tracker-v1.0.tar.gz
//
// ISO/IEC 25010: Maintainability — standardized developer workflows
package main

import (
	"fmt"
	"os"

	"github.com/sovereign-baas-kernel/devtools/internal/deploy"
	"github.com/sovereign-baas-kernel/devtools/internal/init"
	"github.com/sovereign-baas-kernel/devtools/internal/package"
	"github.com/sovereign-baas-kernel/devtools/internal/test"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	root := &cobra.Command{
		Use:   "baas-devtool",
		Short: "Sovereign BaaS Developer Toolkit",
		Long: `The baas-devtool CLI scaffolds, tests, packages, and deploys
Hyperledger Fabric chaincode for Zimbabwean blockchain applications.

Templates cover agricultural provenance, supply chain, mobile money,
property registry, education credentials, and healthcare records.`,
		Version: version,
	}

	root.AddCommand(initCmd())
	root.AddCommand(testCmd())
	root.AddCommand(packageCmd())
	root.AddCommand(deployCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func initCmd() *cobra.Command {
	var template, name string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Scaffold a new chaincode project from a template",
		Example: `  baas-devtool init --template agricultural-provenance --name coffee-tracker
  baas-devtool init -t mobile-money-reconciliation -n ecocash-ledger`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return initscaffold.Run(template, name, ".")
		},
	}
	cmd.Flags().StringVarP(&template, "template", "t", "", "Template name (required)")
	cmd.Flags().StringVarP(&name, "name", "n", "", "Project name (required)")
	_ = cmd.MarkFlagRequired("template")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func testCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "Run chaincode unit tests with mock stub",
		Long:  `Executes 'go test ./...' inside the current chaincode project.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return testrunner.Run(".")
		},
	}
}

func packageCmd() *cobra.Command {
	var label string
	cmd := &cobra.Command{
		Use:   "package",
		Short: "Package chaincode as a Docker image and tarball",
		Example: `  baas-devtool package --label coffee-tracker-v1.0`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return packagebuilder.Run(".", label)
		},
	}
	cmd.Flags().StringVarP(&label, "label", "l", "", "Chaincode package label (required)")
	_ = cmd.MarkFlagRequired("label")
	return cmd
}

func deployCmd() *cobra.Command {
	var channel, pkg, gateway string
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy packaged chaincode to a channel via REST Gateway",
		Example: `  baas-devtool deploy --channel ecocash-channel --package coffee-tracker-v1.0.tar.gz --gateway https://api.baas.zw`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return deployclient.Run(deployclient.Config{
				Channel: channel,
				Package: pkg,
				Gateway: gateway,
			})
		},
	}
	cmd.Flags().StringVarP(&channel, "channel", "c", "", "Channel name (required)")
	cmd.Flags().StringVarP(&pkg, "package", "p", "", "Package file path (required)")
	cmd.Flags().StringVarP(&gateway, "gateway", "g", "", "REST Gateway endpoint")
	_ = cmd.MarkFlagRequired("channel")
	_ = cmd.MarkFlagRequired("package")
	return cmd
}
