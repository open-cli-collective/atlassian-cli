package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/open-cli-collective/cli-common/secretout"

	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
	jtkpresent "github.com/open-cli-collective/jira-ticket-cli/internal/present"
)

func newExportCmd(opts *root.Options) *cobra.Command {
	var compact bool
	var sink secretout.Sink

	cmd := &cobra.Command{
		Use:   "export <rule-id>",
		Short: "Export automation rule as JSON",
		Long: `Export the full automation rule definition as JSON.

This validates and formats the JSON returned by the API, suitable for
editing and re-importing via 'jtk auto update'. Output is always JSON.

A rule can hold secrets, such as a webhook URL or a web request's Authorization
header. A value that looks like one prints as <redacted>, and stderr says how many
there are. --to-file writes the rule with them. 'jtk auto update' and 'jtk auto
create' refuse a file that has <redacted> in it.

RECOMMENDED WORKFLOW:
  jtk auto export <rule-id> --to-file rule.json
  # Edit rule.json — only change fields you understand
  jtk auto update <rule-id> --file rule.json`,
		Example: `  jtk automation export 12345
  jtk auto export 12345 --to-file rule.json
  jtk auto export 12345 --compact`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExport(cmd.Context(), opts, args[0], compact, sink)
		},
	}

	cmd.Flags().BoolVar(&compact, "compact", false, "Output minified JSON")
	secretout.AddFlags(cmd.Flags(), &sink, "the rule with its secrets")

	return cmd
}

func runExport(ctx context.Context, opts *root.Options, ruleID string, compact bool, sink secretout.Sink) error {
	if err := sink.Check(); err != nil {
		return err
	}

	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	raw, err := client.GetAutomationRuleRaw(ctx, ruleID)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if compact {
		err = json.Compact(&buf, raw)
	} else {
		err = json.Indent(&buf, raw, "", "  ")
	}
	if err != nil {
		return fmt.Errorf("formatting automation rule JSON: %w", err)
	}

	buf.WriteByte('\n')

	if sink.Delivers() {
		where, err := sink.Deliver(ctx, buf.Bytes(), opts.Stdout, opts.Stderr)
		if err != nil {
			return err
		}
		return jtkpresent.Emit(opts, jtkpresent.AutomationPresenter{}.PresentExportDelivered(ruleID, where))
	}

	rule, redacted := buf.Bytes(), 0
	if !sink.Reveal {
		rule, redacted, err = redactRule(rule)
		if err != nil {
			return err
		}
	}
	if _, err := opts.Stdout.Write(rule); err != nil {
		return err
	}
	if redacted > 0 {
		return jtkpresent.Emit(opts, jtkpresent.AutomationPresenter{}.PresentExportRedacted(ruleID, redacted))
	}
	return nil
}
