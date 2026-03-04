package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var runsLimit int

var runsCmd = &cobra.Command{
	Use:   "runs",
	Short: "List recent runs for a specific pipeline",
	Long: `Lists the most recent runs for a given pipeline, showing run ID,
state, result, branch, start time, finish time, and duration.`,
	Example: `  azure-pipeline runs --pipeline-id 42
  azure-pipeline runs --pipeline-id 42 --limit 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pipelineID, err := cmd.Flags().GetInt("pipeline-id")
		if err != nil || pipelineID == 0 {
			return fmt.Errorf("--pipeline-id is required (e.g. --pipeline-id 42)")
		}

		client, err := newClient()
		if err != nil {
			return err
		}

		spinner, _ := pterm.DefaultSpinner.Start(fmt.Sprintf("Fetching runs for pipeline %d...", pipelineID))

		runs, err := client.ListRuns(pipelineID)
		if err != nil {
			spinner.Fail("Failed to fetch runs")
			return err
		}

		if len(runs) == 0 {
			spinner.Info("No runs found for this pipeline")
			return nil
		}

		// Apply limit
		if runsLimit > 0 && len(runs) > runsLimit {
			runs = runs[:runsLimit]
		}

		spinner.Success(fmt.Sprintf("Found %d run(s)", len(runs)))
		fmt.Println()

		pterm.DefaultSection.Printf("Pipeline %d — Recent Runs", pipelineID)

		tableData := pterm.TableData{
			{"Run ID", "State", "Result", "Branch", "Started", "Finished", "Duration"},
		}

		for _, r := range runs {
			branch := "—"
			if self, ok := r.Resources.Repositories["self"]; ok && self.RefName != "" {
				branch = self.RefName
				// Trim refs/heads/ prefix for readability
				if len(branch) > 11 && branch[:11] == "refs/heads/" {
					branch = branch[11:]
				}
			}

			started := r.CreatedDate.Local().Format("2006-01-02 15:04")

			finished := "—"
			duration := "—"
			if r.FinishedDate != nil {
				finished = r.FinishedDate.Local().Format("2006-01-02 15:04")
				duration = formatDuration(r.FinishedDate.Sub(r.CreatedDate))
			}

			tableData = append(tableData, []string{
				fmt.Sprintf("%d", r.ID),
				colorState(string(r.State)),
				colorResult(string(r.Result)),
				branch,
				started,
				finished,
				duration,
			})
		}

		if err := pterm.DefaultTable.WithHasHeader().WithData(tableData).Render(); err != nil {
			fmt.Fprintln(os.Stderr, "render error:", err)
		}

		return nil
	},
}

func init() {
	runsCmd.Flags().Int("pipeline-id", 0, "Pipeline ID to list runs for (required)")
	runsCmd.Flags().IntVar(&runsLimit, "limit", 10, "Maximum number of runs to display")
	rootCmd.AddCommand(runsCmd)
}

// colorState returns a pterm-styled string for a run state.
func colorState(state string) string {
	switch state {
	case "completed":
		return pterm.FgGreen.Sprint(state)
	case "inProgress":
		return pterm.FgCyan.Sprint(state)
	case "canceling":
		return pterm.FgYellow.Sprint(state)
	default:
		return pterm.FgGray.Sprint(state)
	}
}

// formatDuration formats a time.Duration into a human-readable string (e.g. "2m 34s").
func formatDuration(d time.Duration) string {
	total := int(d.Seconds())
	if total < 0 {
		total = 0
	}
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
