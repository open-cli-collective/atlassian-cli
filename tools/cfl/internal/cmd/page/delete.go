package page

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/open-cli-collective/atlassian-go/prompt"

	"github.com/open-cli-collective/confluence-cli/internal/cmd/root"
	cflpresent "github.com/open-cli-collective/confluence-cli/internal/present"
)

type deleteOptions struct {
	*root.Options
	force bool
}

func newDeleteCmd(rootOpts *root.Options) *cobra.Command {
	opts := &deleteOptions{Options: rootOpts}

	cmd := &cobra.Command{
		Use:   "delete <page-id>",
		Short: "Delete a page",
		Long:  `Delete a Confluence page by its ID.`,
		Example: `  # Delete a page
  cfl page delete 12345

  # Delete without confirmation
  cfl page delete 12345 --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDelete(cmd.Context(), args[0], opts)
		},
	}

	cmd.Flags().BoolVarP(&opts.force, "force", "f", false, "Skip confirmation prompt")

	return cmd
}

func runDelete(ctx context.Context, pageID string, opts *deleteOptions) error {
	// §3.4: short-circuit BEFORE any API call so a confirmation that cannot
	// be asked (--non-interactive, or stdin not a terminal) fails even if the page lookup
	// would have failed first (auth/not-found/network).
	if err := prompt.CheckConfirm(opts.force, opts.NonInteractive, opts.Stdin); err != nil {
		return err
	}

	client, err := opts.APIClient()
	if err != nil {
		return err
	}

	// nil opts: body content is not needed, only title for the confirmation prompt
	page, err := client.GetPage(ctx, pageID, nil)
	if err != nil {
		return err
	}

	if !opts.force && !opts.NonInteractive {
		_, _ = fmt.Fprintf(opts.Stderr, "About to delete page: %s (ID: %s)\n", page.Title, page.ID)
		_, _ = fmt.Fprint(opts.Stderr, "Are you sure? [y/N]: ")
	}
	confirmed, err := prompt.ConfirmOrFail(opts.force, opts.NonInteractive, opts.Stdin)
	if err != nil {
		return err
	}
	if !confirmed {
		return cflpresent.Emit(opts.Options, cflpresent.PresentDeletionCancelled())
	}

	if err := client.DeletePage(ctx, pageID); err != nil {
		return err
	}

	return cflpresent.Emit(opts.Options, cflpresent.PagePresenter{}.PresentDelete(page))
}
