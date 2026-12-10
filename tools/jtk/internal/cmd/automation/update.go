package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/open-cli-collective/atlassian-go/present"

	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
	"github.com/open-cli-collective/jira-ticket-cli/internal/mutation"
	jtkpresent "github.com/open-cli-collective/jira-ticket-cli/internal/present"
)

func newUpdateCmd(opts *root.Options) *cobra.Command {
	var filePath string

	cmd := &cobra.Command{
		Use:   "update <rule-id>",
		Short: "Update an automation rule from a JSON file",
		Long: `Update an automation rule by replacing it with a JSON file.

IMPORTANT: Always export the current rule first before editing:

  jtk auto export <rule-id> --to-file rule.json
  # Edit rule.json — only change fields you understand
  jtk auto update <rule-id> --file rule.json

Automation rule components (triggers, conditions, actions) use undocumented
schemas. Only modify fields you understand. If you are unsure what a field
does, do not change it.

The safest edits are to rule metadata: name, description, labels, and
enabled/disabled state (prefer 'jtk auto enable/disable' for state changes).
Component-level edits require understanding of the specific Jira instance's
field mappings and workflow configuration.

Automation reads are eventually consistent. The write is applied on success,
but an 'export'/'get' issued immediately afterward may briefly return the
prior definition — so a re-export run right away (e.g. to refresh a backup)
can look like the update was dropped when it was not. Re-read after a moment
to confirm.`,
		Example: `  jtk automation update 12345 --file rule.json
  jtk auto update 12345 --file updated-rule.json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd.Context(), opts, args[0], filePath)
		},
	}

	cmd.Flags().StringVarP(&filePath, "file", "F", "", "Path to JSON file containing the rule definition (required)")
	_ = cmd.MarkFlagRequired("file")

	return cmd
}

func runUpdate(ctx context.Context, opts *root.Options, ruleID, filePath string) error {
	data, err := os.ReadFile(filePath) //nolint:gosec // CLI tool reads user-provided file paths
	if err != nil {
		return err
	}

	if !json.Valid(data) {
		return fmt.Errorf("file %s does not contain valid JSON", filePath)
	}
	if err := refuseRedacted(filePath, data); err != nil {
		return err
	}

	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	if err := client.UpdateAutomationRule(ctx, ruleID, json.RawMessage(data)); err != nil {
		return err
	}

	if opts.EmitIDOnly() {
		return jtkpresent.EmitIDs(opts, []string{ruleID})
	}

	// Automation reads are eventually consistent: a re-export/get issued right
	// after this write can briefly return the prior definition even though the
	// update was applied. Surface that so callers (and scripts that re-export
	// to a backup) don't mistake replication lag for a dropped update. The
	// post-state shown below is fetched with bounded retries but can itself
	// land on a lagging replica.
	if opts.Stderr != nil {
		fmt.Fprintln(opts.Stderr,
			"Note: automation reads are eventually consistent — an immediate re-export/get may briefly show the prior rule definition even though this update was applied. Re-read after a moment to confirm.")
	}

	return mutation.WriteAndPresent(ctx, opts, mutation.Config{
		Write: func(_ context.Context) (string, error) {
			return ruleID, nil
		},
		Fetch: func(ctx context.Context, id string) (*present.OutputModel, error) {
			rule, err := client.GetAutomationRule(ctx, id)
			if err != nil {
				return nil, err
			}
			return jtkpresent.AutomationPresenter{}.PresentDetail(rule, false), nil
		},
		Fallback: func(id string) *present.OutputModel {
			return jtkpresent.AutomationPresenter{}.PresentUpdated(id)
		},
	})
}
