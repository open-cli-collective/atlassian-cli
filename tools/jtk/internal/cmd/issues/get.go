package issues

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
	jtkpresent "github.com/open-cli-collective/jira-ticket-cli/internal/present"
	"github.com/open-cli-collective/jira-ticket-cli/internal/present/projection"
)

func newGetCmd(opts *root.Options) *cobra.Command {
	var fieldsFlag string
	var customFields bool
	var bodyFormatFlag string
	var bodyFormat jtkpresent.BodyFormat

	cmd := &cobra.Command{
		Use:   "get <issue-key> [issue-key...]",
		Short: "Get issue details",
		Long: `Retrieve and display details for a specific issue, or a summary table when multiple keys are given.

The description prints as plain text by default (--body-format text), truncated
unless --fulltext is set. --body-format markdown prints it as Markdown, with
link URLs, bold, italic, code, headings and numbered lists, and --body-format
adf prints its ADF JSON as Jira returned it, on one line. Both print the whole
description, last, after the "Description:" line; they take a single issue key
and cannot be combined with --fields or --custom-fields. --id takes precedence.

Markdown passed back to issues update --description gives the same document for
everything Markdown can write. Content with no Markdown form prints as text: a
mention, status or emoji its text, a date as YYYY-MM-DD, a smart link as a URL;
panels and expands print their content; images, files and macros are left out.
Use --body-format adf for an exact copy that --description accepts as is, and
when the printed Markdown holds \n, \t or \\, which --description reads as
escapes.`,
		Example: `  jtk issues get PROJ-123
  jtk issues get PROJ-123 PROJ-456 PROJ-789
  jtk issues get PROJ-123 --fulltext
  jtk issues get PROJ-123 --id
  jtk issues get PROJ-123 --fields Status,Assignee
  jtk issues get PROJ-123 --fields "Issue Type"
  jtk issues get PROJ-123 --custom-fields
  jtk issues get PROJ-123 --body-format markdown
  jtk issues get PROJ-123 --body-format adf`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.MinimumNArgs(1)(cmd, args); err != nil {
				return err
			}
			var err error
			bodyFormat, err = jtkpresent.ParseBodyFormat(bodyFormatFlag)
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if bodyFormat != jtkpresent.BodyFormatText && !opts.EmitIDOnly() {
				switch {
				case len(args) > 1:
					return fmt.Errorf("--body-format %s is only supported with a single issue key", bodyFormat)
				case fieldsFlag != "":
					return fmt.Errorf("--fields is only supported with --body-format text")
				case customFields:
					return fmt.Errorf("--custom-fields is only supported with --body-format text")
				}
				return runGetBody(cmd.Context(), opts, args[0], bodyFormat)
			}
			if len(args) > 1 {
				if fieldsFlag != "" {
					return fmt.Errorf("--fields is only supported with a single issue key")
				}
				if customFields {
					return fmt.Errorf("--custom-fields is only supported with a single issue key")
				}
				return runGetMulti(cmd.Context(), opts, args)
			}
			return runGet(cmd.Context(), opts, args[0], opts.IsFullText(), fieldsFlag, customFields)
		},
	}

	cmd.Flags().StringVar(&fieldsFlag, "fields", "", "Comma-separated display fields (labels, Jira field IDs, or human names)")
	cmd.Flags().BoolVar(&customFields, "custom-fields", false, "Append custom fields section to output")
	cmd.Flags().StringVar(&bodyFormatFlag, "body-format", string(jtkpresent.BodyFormatText), jtkpresent.BodyFormatUsage)

	return cmd
}

// runGetBody prints one issue with its description in a markdown or adf format.
func runGetBody(ctx context.Context, opts *root.Options, issueKey string, format jtkpresent.BodyFormat) error {
	client, err := opts.APIClient()
	if err != nil {
		return err
	}
	issue, err := client.GetIssue(ctx, issueKey)
	if err != nil {
		return err
	}
	return jtkpresent.Emit(opts, jtkpresent.IssuePresenter{}.PresentDetailBody(issue, format))
}

func runGet(ctx context.Context, opts *root.Options, issueKey string, noTruncate bool, fieldsFlag string, customFields bool) error {
	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	if opts.EmitIDOnly() {
		issue, err := client.GetIssue(ctx, issueKey)
		if err != nil {
			return err
		}
		return jtkpresent.EmitIDs(opts, []string{issue.Key})
	}

	selected, projected, err := projection.Resolve(
		ctx,
		jtkpresent.IssueDetailSpec,
		fieldsFlag,
		fieldsFetcher(client),
		"issues get",
	)
	if err != nil {
		return err
	}

	issue, err := client.GetIssue(ctx, issueKey)
	if err != nil {
		return err
	}

	presenter := jtkpresent.IssuePresenter{}

	if projected {
		model := presenter.PresentDetailProjection(issue, client.IssueURL(issue.Key), noTruncate)
		jtkpresent.AppendDynamicDetailFields(model, issue, projection.DynamicSpecs(selected))
		projection.ApplyToDetailInModel(model, selected)
		if customFields {
			jtkpresent.AppendIssueCustomFields(ctx, fieldsFetcher(client), issue, model)
		}
		return jtkpresent.Emit(opts, model)
	}
	model := presenter.PresentDetail(issue, client.IssueURL(issue.Key), false, noTruncate)
	if customFields {
		jtkpresent.AppendIssueCustomFields(ctx, fieldsFetcher(client), issue, model)
	}
	return jtkpresent.Emit(opts, model)
}

func runGetMulti(ctx context.Context, opts *root.Options, issueKeys []string) error {
	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	if opts.EmitIDOnly() {
		ids := make([]string, 0, len(issueKeys))
		for _, key := range issueKeys {
			issue, err := client.GetIssue(ctx, key)
			if err != nil {
				return err
			}
			ids = append(ids, issue.Key)
		}
		return jtkpresent.EmitIDs(opts, ids)
	}

	issues := make([]api.Issue, 0, len(issueKeys))
	for _, key := range issueKeys {
		issue, err := client.GetIssue(ctx, key)
		if err != nil {
			return err
		}
		issues = append(issues, *issue)
	}

	model := jtkpresent.IssuePresenter{}.PresentList(issues, false)
	return jtkpresent.Emit(opts, model)
}
