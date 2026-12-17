// Package present provides presenters that map domain types to presentation models.
package present

import (
	"fmt"
	"strings"

	"github.com/open-cli-collective/atlassian-go/present"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/present/projection"
)

// CommentPresenter creates presentation models for comment data.
type CommentPresenter struct{}

// CommentListSpec declares the columns emitted by PresentList /
// PresentListWithPagination. Order MUST match the hardcoded Headers in
// PresentList. None of these have a Jira FieldID — comment fields are
// not Jira issue fields, so resolve.go's slow path will never find a
// match and unknown tokens correctly return UnknownFieldError.
var CommentListSpec = projection.Registry{
	{Header: "ID", Identity: true},
	{Header: "AUTHOR"},
	{Header: "CREATED"},
	{Header: "UPDATED", Optional: true},
	{Header: "VISIBILITY", Optional: true},
	{Header: "BODY"},
}

// PresentList creates a table view for a list of comments. Optional
// adds UPDATED and VISIBILITY columns. Fulltext disables body truncation.
func (CommentPresenter) PresentList(comments []api.Comment, includeOptional, fulltext bool) *present.OutputModel {
	var headers []string
	if includeOptional {
		headers = []string{"ID", "AUTHOR", "CREATED", "UPDATED", "VISIBILITY", "BODY"}
	} else {
		headers = []string{"ID", "AUTHOR", "CREATED", "BODY"}
	}

	rows := make([]present.Row, len(comments))
	for i, c := range comments {
		author := "Unknown"
		if c.Author.DisplayName != "" {
			author = c.Author.DisplayName
		}
		body := ""
		if c.Body != nil {
			body = c.Body.ToPlainText()
			if !fulltext && len(body) > 100 {
				body = body[:100] + "..."
			}
		}
		if includeOptional {
			rows[i] = present.Row{
				Cells: []string{c.ID, author, OrDash(c.Created), OrDash(c.Updated), formatVisibility(c.Visibility), body},
			}
		} else {
			rows[i] = present.Row{
				Cells: []string{c.ID, author, FormatTime(c.Created), body},
			}
		}
	}
	return &present.OutputModel{
		Sections: []present.Section{
			&present.TableSection{Headers: headers, Rows: rows},
		},
	}
}

// PresentListWithPagination wraps PresentList and appends a stderr-bound
// pagination hint when hasMore is true.
func (p CommentPresenter) PresentListWithPagination(comments []api.Comment, includeOptional, fulltext, hasMore bool, nextToken string) *present.OutputModel {
	model := p.PresentList(comments, includeOptional, fulltext)
	model.Sections = AppendPaginationHintWithToken(model.Sections, hasMore, nextToken)
	return model
}

// PresentBlocksWithPagination prints each comment as the block `comments add`
// prints, "ISSUE-KEY #ID — Author, Date" and then the body, with the body in a
// markdown or adf format and in full. Blocks are separated by a blank line. A
// table cannot carry these bodies: a cell is one line, and its pipes are escaped.
func (CommentPresenter) PresentBlocksWithPagination(issueKey string, comments []api.Comment, format BodyFormat, hasMore bool, nextToken string) *present.OutputModel {
	var sections []present.Section
	for i := range comments {
		c := &comments[i]
		if i > 0 {
			sections = append(sections, msg(""))
		}
		sections = append(sections, msg(commentHeader(issueKey, c)))
		if body := renderBody(c.Body, c.BodyRaw, format); body != "" {
			sections = append(sections, msg(body))
		}
	}
	sections = AppendPaginationHintWithToken(sections, hasMore, nextToken)
	return &present.OutputModel{Sections: sections}
}

func commentHeader(issueKey string, c *api.Comment) string {
	author := "Unknown"
	if c.Author.DisplayName != "" {
		author = c.Author.DisplayName
	}
	return fmt.Sprintf("%s #%s — %s, %s", issueKey, c.ID, author, FormatTime(c.Created))
}

// PresentAddedDetail creates a post-state detail block for a newly added comment.
// Matches the spec shape: "ISSUE-KEY #ID — Author, Date\nBody text"
func (CommentPresenter) PresentAddedDetail(issueKey string, c *api.Comment) *present.OutputModel {
	body := ""
	if c.Body != nil {
		body = strings.TrimRight(c.Body.ToPlainText(), "\n")
	}
	sections := []present.Section{
		&present.MessageSection{
			Kind:    present.MessageSuccess,
			Message: commentHeader(issueKey, c),
			Stream:  present.StreamStdout,
		},
	}
	if body != "" {
		sections = append(sections, &present.MessageSection{
			Kind:    present.MessageInfo,
			Message: body,
			Stream:  present.StreamStdout,
		})
	}
	return &present.OutputModel{Sections: sections}
}

// PresentAdded creates a success message for comment addition.
func (CommentPresenter) PresentAdded(commentID, issueKey string) *present.OutputModel {
	return &present.OutputModel{
		Sections: []present.Section{
			&present.MessageSection{
				Kind:    present.MessageSuccess,
				Message: fmt.Sprintf("Added comment %s to %s", commentID, issueKey),
				Stream:  present.StreamStdout,
			},
		},
	}
}

// PresentUpdateCancelled creates an info message for a declined update.
func (CommentPresenter) PresentUpdateCancelled() *present.OutputModel {
	return &present.OutputModel{
		Sections: []present.Section{
			&present.MessageSection{
				Kind:    present.MessageInfo,
				Message: "Update cancelled.",
				Stream:  present.StreamStdout,
			},
		},
	}
}

// PresentDeleted creates a success message for comment deletion.
func (CommentPresenter) PresentDeleted(commentID, issueKey string) *present.OutputModel {
	return &present.OutputModel{
		Sections: []present.Section{
			&present.MessageSection{
				Kind:    present.MessageSuccess,
				Message: fmt.Sprintf("Deleted comment %s from %s", commentID, issueKey),
				Stream:  present.StreamStdout,
			},
		},
	}
}

func formatVisibility(v *api.CommentVisibility) string {
	if v == nil {
		return "-"
	}
	return OrDash(v.Value)
}

// PresentEmpty creates an info message when no comments are found.
func (CommentPresenter) PresentEmpty(issueKey string) *present.OutputModel {
	return &present.OutputModel{
		Sections: []present.Section{
			&present.MessageSection{
				Kind:    present.MessageInfo,
				Message: fmt.Sprintf("No comments on %s", issueKey),
				Stream:  present.StreamStdout,
			},
		},
	}
}
