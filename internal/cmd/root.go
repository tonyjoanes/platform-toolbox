package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tonyjoanes/platform-toolbox/internal/azure"
)

var (
	org     string
	project string
	token   string
)

var rootCmd = &cobra.Command{
	Use:   "azure-pipeline",
	Short: "Azure DevOps pipeline status tool",
	Long: `azure-pipeline is a CLI tool for DevOps engineers to inspect
Azure DevOps pipeline runs — view statuses, results, and run details
directly from your terminal without opening a browser.

Configuration can be provided via flags or environment variables:
  AZURE_DEVOPS_ORG      Azure DevOps organisation name
  AZURE_DEVOPS_PROJECT  Project name
  AZURE_DEVOPS_PAT      Personal Access Token`,
}

// Execute is the entry point called from main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&org, "org", "", "Azure DevOps organisation (env: AZURE_DEVOPS_ORG)")
	rootCmd.PersistentFlags().StringVar(&project, "project", "", "Azure DevOps project (env: AZURE_DEVOPS_PROJECT)")
	rootCmd.PersistentFlags().StringVar(&token, "token", "", "Personal Access Token (env: AZURE_DEVOPS_PAT)")
}

// newClient resolves config from flags → env vars and builds an Azure client.
// Returns a clear error if any required value is missing.
func newClient() (*azure.Client, error) {
	resolvedOrg := firstNonEmpty(org, os.Getenv("AZURE_DEVOPS_ORG"))
	resolvedProject := firstNonEmpty(project, os.Getenv("AZURE_DEVOPS_PROJECT"))
	resolvedToken := firstNonEmpty(token, os.Getenv("AZURE_DEVOPS_PAT"))

	var missing []string
	if resolvedOrg == "" {
		missing = append(missing, "org (--org or AZURE_DEVOPS_ORG)")
	}
	if resolvedProject == "" {
		missing = append(missing, "project (--project or AZURE_DEVOPS_PROJECT)")
	}
	if resolvedToken == "" {
		missing = append(missing, "token (--token or AZURE_DEVOPS_PAT)")
	}
	if len(missing) > 0 {
		msg := "missing required configuration:\n"
		for _, m := range missing {
			msg += "  • " + m + "\n"
		}
		return nil, fmt.Errorf(msg)
	}

	return azure.NewClient(resolvedOrg, resolvedProject, resolvedToken), nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
