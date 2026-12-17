package present

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/open-cli-collective/atlassian-go/present"
	"github.com/open-cli-collective/atlassian-go/testutil"

	"github.com/open-cli-collective/jira-ticket-cli/api"
)

// bodyADF is the issue #517 example plus a mention and a panel, in the key
// order and with the attributes the Jira editor stores. A long code line makes
// it longer than any text truncation limit.
const bodyADF = `{"version":1,"type":"doc","content":[` +
	`{"type":"paragraph","content":[{"type":"text","text":"PROJ-2","marks":[{"type":"link","attrs":{"href":"https://example.atlassian.net/browse/PROJ-2"}}]},{"type":"text","text":" is a sub-task of "},{"type":"text","text":"PROJ-1","marks":[{"type":"strong"}]},{"type":"text","text":"."}]},` +
	`{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Acceptance criteria"}]},` +
	`{"type":"orderedList","attrs":{"order":1},"content":[` +
	`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"The "},{"type":"text","text":"events.paused","marks":[{"type":"code"}]},{"type":"text","text":" column is no longer read."}]}]},` +
	`{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"PR 14","marks":[{"type":"link","attrs":{"href":"https://github.com/org/repo/pull/14"}}]},{"type":"text","text":" is merged."}]}]}]},` +
	`{"type":"paragraph","content":[{"type":"text","text":"Ask "},{"type":"mention","attrs":{"id":"5b10ac8d82e05b22cc7d4ef5","text":"@Jane Doe","localId":"m1"}},{"type":"text","text":"."}]},` +
	`{"type":"panel","attrs":{"panelType":"info"},"content":[{"type":"paragraph","content":[{"type":"text","text":"Deploy after the freeze."}]}]},` +
	`{"type":"codeBlock","attrs":{"language":"sql"},"content":[{"type":"text","text":"SELECT id, paused, created_at, updated_at, owner_id, region FROM events WHERE paused = 1 AND region = 'eu-west-1';"}]}]}`

const bodyMarkdown = "[PROJ-2](https://example.atlassian.net/browse/PROJ-2) is a sub-task of **PROJ-1**.\n\n" +
	"## Acceptance criteria\n\n" +
	"1. The `events.paused` column is no longer read.\n" +
	"2. [PR 14](https://github.com/org/repo/pull/14) is merged.\n\n" +
	"Ask @Jane Doe.\n\n" +
	"Deploy after the freeze.\n\n" +
	"```sql\nSELECT id, paused, created_at, updated_at, owner_id, region FROM events WHERE paused = 1 AND region = 'eu-west-1';\n```"

func bodyIssue(t *testing.T) *api.Issue {
	t.Helper()
	var desc api.Description
	testutil.RequireNoError(t, json.Unmarshal([]byte(bodyADF), &desc))
	return &api.Issue{
		Key: "PROJ-3",
		Fields: api.IssueFields{
			Summary:     "Stop reading events.paused",
			Description: &desc,
			Status:      &api.Status{Name: "Open"},
			IssueType:   &api.IssueType{Name: "Task"},
			Priority:    &api.Priority{Name: "Medium"},
			Updated:     "2026-04-16T10:00:00.000+0000",
		},
	}
}

func bodyComments(t *testing.T) []api.Comment {
	t.Helper()
	var comments []api.Comment
	data := `[{"id":"10","author":{"displayName":"Jane Doe"},"created":"2026-04-16T10:00:00.000+0000","body":` + bodyADF + `},` +
		`{"id":"11","author":{"displayName":"Bob"},"created":"2026-04-17T10:00:00.000+0000","body":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"a | b"}]}]}}]`
	testutil.RequireNoError(t, json.Unmarshal([]byte(data), &comments))
	return comments
}

func TestParseBodyFormat(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"text", "markdown", "adf"} {
		got, err := ParseBodyFormat(value)
		testutil.RequireNoError(t, err)
		testutil.Equal(t, got, BodyFormat(value))
	}
	for _, value := range []string{"", "md", "Markdown", "json", "xhtml"} {
		_, err := ParseBodyFormat(value)
		testutil.Error(t, err)
		testutil.Equal(t, err.Error(), `invalid body format "`+value+`": must be text, markdown, or adf`)
	}
}

const bodyIssueHeader = "PROJ-3  Stop reading events.paused\n" +
	"Status: Open   Type: Task   Priority: Medium   Points: -\n" +
	"Assignee: Unassigned   Updated: 2026-04-16\n" +
	"\n" +
	"Description:\n"

func TestIssuePresenter_PresentDetailBody_Markdown(t *testing.T) {
	t.Parallel()
	out := present.Render(IssuePresenter{}.PresentDetailBody(bodyIssue(t), BodyFormatMarkdown), present.StyleAgent)
	testutil.Equal(t, out.Stdout, bodyIssueHeader+bodyMarkdown+"\n")
	testutil.Equal(t, out.Stderr, "")
}

func TestIssuePresenter_PresentDetailBody_ADF(t *testing.T) {
	t.Parallel()
	out := present.Render(IssuePresenter{}.PresentDetailBody(bodyIssue(t), BodyFormatADF), present.StyleAgent)
	testutil.Equal(t, out.Stdout, bodyIssueHeader+bodyADF+"\n")

	body := strings.TrimPrefix(out.Stdout, bodyIssueHeader)
	var doc struct {
		Type    string            `json:"type"`
		Version int               `json:"version"`
		Content []json.RawMessage `json:"content"`
	}
	testutil.RequireNoError(t, json.Unmarshal([]byte(body), &doc))
	testutil.Equal(t, doc.Type, "doc")
	testutil.Equal(t, doc.Version, 1)
	testutil.Equal(t, len(doc.Content), 6)
}

// The text format keeps the existing truncated plain-text view.
func TestIssuePresenter_PresentDetail_TextUnchanged(t *testing.T) {
	t.Parallel()
	out := present.Render(IssuePresenter{}.PresentDetail(bodyIssue(t), "", false, false), present.StyleAgent)
	testutil.Contains(t, out.Stdout, "Description:\nPROJ-2 is a sub-task of PROJ-1.\n")
	testutil.Contains(t, out.Stdout, "[truncated — use --fulltext for complete body]")
}

func TestIssuePresenter_PresentDetailBody_NoDescription(t *testing.T) {
	t.Parallel()
	issue := bodyIssue(t)
	issue.Fields.Description = nil
	for _, format := range []BodyFormat{BodyFormatMarkdown, BodyFormatADF} {
		out := present.Render(IssuePresenter{}.PresentDetailBody(issue, format), present.StyleAgent)
		testutil.Equal(t, out.Stdout, strings.TrimSuffix(bodyIssueHeader, "\nDescription:\n"))
	}
}

func TestCommentPresenter_PresentBlocks_Markdown(t *testing.T) {
	t.Parallel()
	model := CommentPresenter{}.PresentBlocksWithPagination("PROJ-3", bodyComments(t), BodyFormatMarkdown, true, "2")
	out := present.Render(model, present.StyleAgent)
	testutil.Equal(t, out.Stdout, "PROJ-3 #10 — Jane Doe, 2026-04-16\n"+bodyMarkdown+"\n"+
		"\n"+
		"PROJ-3 #11 — Bob, 2026-04-17\n"+
		"a | b\n")
	testutil.Equal(t, out.Stderr, "More results available (next: 2)\n")
}

func TestCommentPresenter_PresentBlocks_ADF(t *testing.T) {
	t.Parallel()
	model := CommentPresenter{}.PresentBlocksWithPagination("PROJ-3", bodyComments(t), BodyFormatADF, false, "")
	out := present.Render(model, present.StyleAgent)
	second := `{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"a | b"}]}]}`
	testutil.Equal(t, out.Stdout, "PROJ-3 #10 — Jane Doe, 2026-04-16\n"+bodyADF+"\n"+
		"\n"+
		"PROJ-3 #11 — Bob, 2026-04-17\n"+
		second+"\n")
	testutil.Equal(t, out.Stderr, "")
	for _, line := range []string{bodyADF, second} {
		testutil.True(t, json.Valid([]byte(line)))
	}
}

// A comment with no body prints only its header line.
func TestCommentPresenter_PresentBlocks_EmptyBody(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{{ID: "12", Author: api.User{DisplayName: "Ann"}, Created: "2026-04-18T10:00:00.000+0000"}}
	for _, format := range []BodyFormat{BodyFormatMarkdown, BodyFormatADF} {
		out := present.Render(CommentPresenter{}.PresentBlocksWithPagination("PROJ-3", comments, format, false, ""), present.StyleAgent)
		testutil.Equal(t, out.Stdout, "PROJ-3 #12 — Ann, 2026-04-18\n")
	}
}
