// Package comments provides CLI commands for managing Jira issue comments.
package comments

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/open-cli-collective/atlassian-go/prompt"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
	jtkpresent "github.com/open-cli-collective/jira-ticket-cli/internal/present"
	"github.com/open-cli-collective/jira-ticket-cli/internal/present/projection"
	"github.com/open-cli-collective/jira-ticket-cli/internal/text"
)

// noFieldFetch is the projection.Resolve fetcher for comments. Comment
// fields are not Jira issue fields, so there is no metadata to fetch;
// returning nil routes deferred tokens cleanly to UnknownFieldError
// rather than UnrenderedFieldError or a real network call against
// /rest/api/3/field.
func noFieldFetch(_ context.Context) ([]api.Field, error) { return nil, nil }

// Register registers the comments commands
func Register(parent *cobra.Command, opts *root.Options) {
	cmd := &cobra.Command{
		Use:     "comments",
		Aliases: []string{"comment", "c"},
		Short:   "Manage issue comments",
		Long:    "Commands for viewing and adding comments on issues.",
	}

	cmd.AddCommand(newListCmd(opts))
	cmd.AddCommand(newAddCmd(opts))
	cmd.AddCommand(newUpdateCmd(opts))
	cmd.AddCommand(newDeleteCmd(opts))

	parent.AddCommand(cmd)
}

func newListCmd(opts *root.Options) *cobra.Command {
	var maxResults int
	var nextPageToken string
	var fieldsFlag string
	var bodyFormatFlag string
	var bodyFormat jtkpresent.BodyFormat

	cmd := &cobra.Command{
		Use:   "list <issue-key>",
		Short: "List comments on an issue",
		Long: `List one page of comments on a specific issue.

By default (--body-format text) comments print as a table whose BODY column is
plain text, truncated unless --fulltext is set. --body-format markdown prints
each body as Markdown, with link URLs, bold, italic, code, headings and numbered
lists, and --body-format adf prints its ADF JSON as Jira returned it, on one line.
Both print each comment as a block instead of a table row: a
"ISSUE-KEY #ID — Author, Date" line, as comments add prints it, then the whole
body, with a blank line between comments. They cannot be combined with
--fields; --id takes precedence.

Markdown passed back to comments add or comments update --body gives the same
document for everything Markdown can write. Content with no Markdown form prints
as text: a mention, status or emoji its text, a date as YYYY-MM-DD, a smart link
as a URL; panels and expands print their content; images, files and macros are
left out, and comments update drops them from a body written back. Use
--body-format adf for an exact copy that --body accepts as is: before updating
a comment that has images, and when the printed Markdown holds \n, \t or \\,
which --body reads as escapes.`,
		Example: `  jtk comments list PROJ-123
  jtk comments list PROJ-123 --fulltext
  jtk comments list PROJ-123 --fields ID,AUTHOR
  jtk comments list PROJ-123 --fulltext --fields Body
  jtk comments list PROJ-123 --next-page-token 50
  jtk comments list PROJ-123 --body-format markdown
  jtk comments list PROJ-123 --body-format adf`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(1)(cmd, args); err != nil {
				return err
			}
			if err := jtkpresent.ValidateMax(maxResults); err != nil {
				return err
			}
			var err error
			bodyFormat, err = jtkpresent.ParseBodyFormat(bodyFormatFlag)
			return err
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if bodyFormat != jtkpresent.BodyFormatText && !opts.EmitIDOnly() {
				if fieldsFlag != "" {
					return fmt.Errorf("--fields is only supported with --body-format text")
				}
				return runListBody(cmd.Context(), opts, args[0], maxResults, nextPageToken, bodyFormat)
			}
			return runList(cmd.Context(), opts, args[0], maxResults, nextPageToken, opts.IsFullText(), fieldsFlag)
		},
	}

	cmd.Flags().IntVarP(&maxResults, "max", "m", 50, "Page size")
	cmd.Flags().StringVar(&nextPageToken, "next-page-token", "", "Decimal startAt for the next page")
	cmd.Flags().StringVar(&fieldsFlag, "fields", "", "Comma-separated display fields (labels)")
	cmd.Flags().StringVar(&bodyFormatFlag, "body-format", string(jtkpresent.BodyFormatText), jtkpresent.BodyFormatUsage)

	return cmd
}

// runListBody prints one page of comments as blocks with their bodies in a
// markdown or adf format.
func runListBody(ctx context.Context, opts *root.Options, issueKey string, maxResults int, nextPageToken string, format jtkpresent.BodyFormat) error {
	startAt, err := jtkpresent.ParseStartAtToken(nextPageToken)
	if err != nil {
		return err
	}
	client, err := opts.APIClient()
	if err != nil {
		return err
	}
	result, err := client.GetComments(ctx, issueKey, startAt, maxResults)
	if err != nil {
		return err
	}
	hasMore, nextToken := commentsNextPage(result, maxResults)
	if len(result.Comments) == 0 {
		model := jtkpresent.CommentPresenter{}.PresentEmpty(issueKey)
		model.Sections = jtkpresent.AppendPaginationHintWithToken(model.Sections, hasMore, nextToken)
		return jtkpresent.Emit(opts, model)
	}
	return jtkpresent.Emit(opts, jtkpresent.CommentPresenter{}.PresentBlocksWithPagination(issueKey, result.Comments, format, hasMore, nextToken))
}

func runList(ctx context.Context, opts *root.Options, issueKey string, maxResults int, nextPageToken string, noTruncate bool, fieldsFlag string) error {
	startAt, err := jtkpresent.ParseStartAtToken(nextPageToken)
	if err != nil {
		return err
	}

	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	// Validate flag combinations and resolve --fields before any network call,
	// mirroring runGet ordering. --id suppresses both gates (projection and
	// JSON-vs-fields) because it collapses output to bare IDs regardless.
	idOnly := opts.EmitIDOnly()
	var selected []projection.ColumnSpec
	var projected bool
	spec := jtkpresent.CommentListSpec
	if !idOnly {
		selected, projected, err = projection.Resolve(
			ctx,
			spec,
			fieldsFlag,
			noFieldFetch,
			"comments list",
		)
		if err != nil {
			return err
		}
	}

	result, err := client.GetComments(ctx, issueKey, startAt, maxResults)
	if err != nil {
		return err
	}

	hasMore, nextToken := commentsNextPage(result, maxResults)

	if idOnly {
		ids := make([]string, len(result.Comments))
		for i, c := range result.Comments {
			ids[i] = c.ID
		}
		return jtkpresent.EmitIDsWithPaginationToken(opts, ids, hasMore, nextToken)
	}

	if len(result.Comments) == 0 {
		model := jtkpresent.CommentPresenter{}.PresentEmpty(issueKey)
		model.Sections = jtkpresent.AppendPaginationHintWithToken(model.Sections, hasMore, nextToken)
		return jtkpresent.Emit(opts, model)
	}

	model := jtkpresent.CommentPresenter{}.PresentListWithPagination(
		result.Comments,
		projection.HasOptionalFields(selected, spec),
		noTruncate,
		hasMore,
		nextToken,
	)
	if projected {
		projection.ApplyToTableInModel(model, selected)
	}
	return jtkpresent.Emit(opts, model)
}

// commentsNextPage reports whether more comments follow this page, and the
// --next-page-token that fetches them.
func commentsNextPage(result *api.CommentsResponse, maxResults int) (bool, string) {
	if !commentsHasMore(result.Total, result.StartAt, len(result.Comments), maxResults) {
		return false, ""
	}
	return true, strconv.Itoa(result.StartAt + len(result.Comments))
}

// commentsHasMore computes pagination using the authoritative API metadata,
// falling back to a full-page heuristic when Total is unavailable (Jira Cloud
// occasionally returns Total=0).
//
// When got==0 there are definitionally no more pages, even with the
// heuristic — without this guard, degenerate inputs like (0,0,0,0) would
// falsely report hasMore=true.
func commentsHasMore(total, startAt, got, maxResults int) bool {
	if got == 0 {
		return false
	}
	if total > 0 {
		return startAt+got < total
	}
	return got == maxResults
}

func newAddCmd(opts *root.Options) *cobra.Command {
	var body string

	cmd := &cobra.Command{
		Use:     "add <issue-key>",
		Short:   "Add a comment to an issue",
		Long:    "Add a new comment to an issue.",
		Example: `  jtk comments add PROJ-123 --body "This is my comment"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(cmd.Context(), opts, args[0], body)
		},
	}

	cmd.Flags().StringVarP(&body, "body", "b", "", "Comment text (raw ADF JSON is sent as structured ADF) (required)")
	_ = cmd.MarkFlagRequired("body")

	return cmd
}

func runAdd(ctx context.Context, opts *root.Options, issueKey, body string) error {
	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	// Raw ADF passthrough (e.g. --body "$(cat doc.adf.json)") must reach
	// AddComment unmodified; see text.InterpretEscapesUnlessRawADF.
	comment, err := client.AddComment(ctx, issueKey, text.InterpretEscapesUnlessRawADF(body))
	if err != nil {
		return err
	}

	if opts.EmitIDOnly() {
		return jtkpresent.EmitIDs(opts, []string{comment.ID})
	}

	return jtkpresent.Emit(opts, jtkpresent.CommentPresenter{}.PresentAddedDetail(issueKey, comment))
}

func newUpdateCmd(opts *root.Options) *cobra.Command {
	var body string
	var force bool

	cmd := &cobra.Command{
		Use:   "update <issue-key> <comment-id>",
		Short: "Update a comment on an issue",
		Long:  "Replace the body of an existing comment. The comment keeps its ID and position in the thread. The previous body cannot be recovered.",
		Example: `  # Update a comment (will prompt for confirmation)
  jtk comments update PROJ-123 12345 --body "Corrected text"

  # Update without confirmation
  jtk comments update PROJ-123 12345 --body "Corrected text" --force`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpdate(cmd.Context(), opts, args[0], args[1], body, force)
		},
	}

	cmd.Flags().StringVarP(&body, "body", "b", "", "New comment text (raw ADF JSON is sent as structured ADF) (required)")
	_ = cmd.MarkFlagRequired("body")
	cmd.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")

	return cmd
}

func runUpdate(ctx context.Context, opts *root.Options, issueKey, commentID, body string, force bool) error {
	if err := prompt.CheckConfirm(force, opts.NonInteractive, opts.Stdin); err != nil {
		return err
	}
	if !force && !opts.NonInteractive {
		fmt.Fprintf(opts.Stderr, "This will replace the body of comment %s on %s. The previous body cannot be recovered.\n", commentID, issueKey)
		fmt.Fprint(opts.Stderr, "Are you sure? [y/N]: ")
	}
	confirmed, err := prompt.ConfirmOrFail(force, opts.NonInteractive, opts.Stdin)
	if err != nil {
		return err
	}
	if !confirmed {
		return jtkpresent.Emit(opts, jtkpresent.CommentPresenter{}.PresentUpdateCancelled())
	}

	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	comment, err := client.UpdateComment(ctx, issueKey, commentID, text.InterpretEscapesUnlessRawADF(body))
	if err != nil {
		return err
	}

	if opts.EmitIDOnly() {
		return jtkpresent.EmitIDs(opts, []string{comment.ID})
	}

	return jtkpresent.Emit(opts, jtkpresent.CommentPresenter{}.PresentAddedDetail(issueKey, comment))
}

func newDeleteCmd(opts *root.Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete <issue-key> <comment-id>",
		Short:   "Delete a comment from an issue",
		Long:    "Delete an existing comment from an issue.",
		Example: `  jtk comments delete PROJ-123 12345`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDelete(cmd.Context(), opts, args[0], args[1])
		},
	}

	return cmd
}

func runDelete(ctx context.Context, opts *root.Options, issueKey, commentID string) error {
	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	if err := client.DeleteComment(ctx, issueKey, commentID); err != nil {
		return err
	}

	return jtkpresent.Emit(opts, jtkpresent.CommentPresenter{}.PresentDeleted(commentID, issueKey))
}
