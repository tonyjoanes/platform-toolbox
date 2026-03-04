package cmd

import (
	"fmt"
	"os"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all pipelines with their latest run status",
	Long: `Lists all pipeline definitions in the configured Azure DevOps project,
along with the status and result of the most recent run for each pipeline.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}

		spinner, _ := pterm.DefaultSpinner.Start("Fetching pipelines...")

		pipelines, err := client.ListPipelines()
		if err != nil {
			spinner.Fail("Failed to fetch pipelines")
			return err
		}

		if len(pipelines) == 0 {
			spinner.Info("No pipelines found in this project")
			return nil
		}

		spinner.UpdateText(fmt.Sprintf("Fetching latest runs for %d pipelines...", len(pipelines)))

		tableData := pterm.TableData{
			{"ID", "Pipeline Name", "Run ID", "State", "Result", "Finished"},
		}

		for _, p := range pipelines {
			runs, err := client.ListRuns(p.ID)
			if err != nil {
				// Non-fatal: show the pipeline but mark run as unavailable
				tableData = append(tableData, []string{
					fmt.Sprintf("%d", p.ID),
					p.Name,
					"—",
					"—",
					colorResult("unknown"),
					"—",
				})
				continue
			}

			if len(runs) == 0 {
				tableData = append(tableData, []string{
					fmt.Sprintf("%d", p.ID),
					p.Name,
					"—",
					"—",
					"no runs",
					"—",
				})
				continue
			}

			latest := runs[0]
			finished := "—"
			if latest.FinishedDate != nil {
				finished = latest.FinishedDate.Local().Format("2006-01-02 15:04")
			}

			tableData = append(tableData, []string{
				fmt.Sprintf("%d", p.ID),
				p.Name,
				fmt.Sprintf("%d", latest.ID),
				string(latest.State),
				colorResult(string(latest.Result)),
				finished,
			})
		}

		spinner.Success("Done")
		fmt.Println()

		if err := pterm.DefaultTable.WithHasHeader().WithData(tableData).Render(); err != nil {
			fmt.Fprintln(os.Stderr, "render error:", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

// colorResult returns a pterm-styled string for a run result.
func colorResult(result string) string {
	switch result {
	case "succeeded":
		return pterm.FgGreen.Sprint(result)
	case "failed":
		return pterm.FgRed.Sprint(result)
	case "canceled":
		return pterm.FgYellow.Sprint(result)
	case "inProgress", "canceling":
		return pterm.FgCyan.Sprint(result)
	default:
		return pterm.FgGray.Sprint(result)
	}
}
