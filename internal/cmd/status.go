package cmd

import (
	"fmt"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
	"github.com/tonyjoanes/platform-toolbox/internal/azure"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show detailed status of a specific pipeline run",
	Long:  `Displays full details of a single Azure DevOps pipeline run by pipeline ID and run ID.`,
	Example: `  azure-pipeline status --pipeline-id 42 --run-id 1001
  azure-pipeline status --pipeline-id 42 --run-id 1001 --org myorg --project myproject`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pipelineID, _ := cmd.Flags().GetInt("pipeline-id")
		runID, _ := cmd.Flags().GetInt("run-id")

		if pipelineID == 0 {
			return fmt.Errorf("--pipeline-id is required (e.g. --pipeline-id 42)")
		}
		if runID == 0 {
			return fmt.Errorf("--run-id is required (e.g. --run-id 1001)")
		}

		client, err := newClient()
		if err != nil {
			return err
		}

		spinner, _ := pterm.DefaultSpinner.Start(fmt.Sprintf("Fetching run %d for pipeline %d...", runID, pipelineID))

		run, err := client.GetRun(pipelineID, runID)
		if err != nil {
			spinner.Fail("Failed to fetch run details")
			return err
		}

		spinner.Success("Run details retrieved")
		fmt.Println()

		renderRunDetail(run)
		return nil
	},
}

func init() {
	statusCmd.Flags().Int("pipeline-id", 0, "Pipeline ID (required)")
	statusCmd.Flags().Int("run-id", 0, "Run ID (required)")
	rootCmd.AddCommand(statusCmd)
}

func renderRunDetail(run *azure.PipelineRun) {
	// Header
	pterm.DefaultHeader.
		WithBackgroundStyle(pterm.NewStyle(pterm.BgDarkGray)).
		WithTextStyle(pterm.NewStyle(pterm.FgWhite)).
		Printf(" %s — Run #%d ", run.Pipeline.Name, run.ID)
	fmt.Println()

	// Result banner
	icon := resultIcon(string(run.Result))
	fmt.Printf("%s  State: %s   Result: %s\n\n",
		icon,
		colorState(string(run.State)),
		colorResult(string(run.Result)),
	)

	// Key details as a simple table
	started := run.CreatedDate.Local().Format("2006-01-02 15:04:05")
	finished := "still running"
	duration := "—"
	if run.FinishedDate != nil {
		finished = run.FinishedDate.Local().Format("2006-01-02 15:04:05")
		d := run.FinishedDate.Sub(run.CreatedDate)
		duration = formatDuration(d)
	}

	branch := "—"
	if self, ok := run.Resources.Repositories["self"]; ok && self.RefName != "" {
		branch = self.RefName
		if len(branch) > 11 && branch[:11] == "refs/heads/" {
			branch = branch[11:]
		}
	}

	details := pterm.TableData{
		{"Field", "Value"},
		{"Pipeline ID", fmt.Sprintf("%d", run.Pipeline.ID)},
		{"Pipeline Name", run.Pipeline.Name},
		{"Run ID", fmt.Sprintf("%d", run.ID)},
		{"Run Name", run.Name},
		{"Branch", branch},
		{"Started", started},
		{"Finished", finished},
		{"Duration", duration},
	}

	_ = pterm.DefaultTable.WithHasHeader().WithData(details).Render()

	// Web URL
	if run.Links.Web.Href != "" {
		fmt.Println()
		pterm.FgCyan.Printf("Open in browser: %s\n", run.Links.Web.Href)
	}
}

func resultIcon(result string) string {
	switch result {
	case "succeeded":
		return pterm.FgGreen.Sprint("✔")
	case "failed":
		return pterm.FgRed.Sprint("✖")
	case "canceled":
		return pterm.FgYellow.Sprint("⊘")
	default:
		return pterm.FgGray.Sprint("●")
	}
}
