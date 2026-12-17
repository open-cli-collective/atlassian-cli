package comments

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
)

// commentADF is a comment body as Jira stores it, with a key order and an
// attribute the ADF types would not keep on re-encoding, and a pipe that a
// table cell would escape.
const commentADF = `{"version":1,"type":"doc","content":[{"type":"paragraph","attrs":{"localId":"p1"},"content":[{"type":"text","text":"See "},{"type":"text","text":"PR 14","marks":[{"type":"link","attrs":{"href":"https://github.com/org/repo/pull/14"}}]},{"type":"text","text":" | a"}]},{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"done","marks":[{"type":"strong"}]}]}]}]}]}`

// newBodyFormatCommentsServer serves two comments, the second of three, so a
// next page follows, and counts the requests it gets.
func newBodyFormatCommentsServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"startAt":0,"maxResults":2,"total":3,"comments":[` +
			`{"id":"10","author":{"displayName":"Jane Doe"},"created":"2026-04-16T10:00:00.000+0000","body":` + commentADF + `},` +
			`{"id":"11","author":{"displayName":"Bob"},"created":"2026-04-17T10:00:00.000+0000","body":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"ok"}]}]}}]}`))
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func runListCommand(t *testing.T, server *httptest.Server, idOnly bool, args ...string) (string, string, error) {
	t.Helper()
	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "e@x", APIToken: "t"})
	testutil.RequireNoError(t, err)
	var stdout, stderr bytes.Buffer
	opts := &root.Options{IDOnly: idOnly, Stdout: &stdout, Stderr: &stderr}
	opts.SetAPIClient(client)
	cmd := newListCmd(opts)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestList_BodyFormatMarkdown(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatCommentsServer(t)
	out, errOut, err := runListCommand(t, server, false, "PROJ-3", "--max", "2", "--body-format", "markdown")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, "PROJ-3 #10 — Jane Doe, 2026-04-16\n"+
		"See [PR 14](https://github.com/org/repo/pull/14) | a\n"+
		"\n"+
		"- **done**\n"+
		"\n"+
		"PROJ-3 #11 — Bob, 2026-04-17\n"+
		"ok\n")
	testutil.Equal(t, errOut, "More results available (next: 2)\n")
}

func TestList_BodyFormatADF(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatCommentsServer(t)
	out, _, err := runListCommand(t, server, false, "PROJ-3", "--max", "2", "--body-format", "adf")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, "PROJ-3 #10 — Jane Doe, 2026-04-16\n"+
		commentADF+"\n"+
		"\n"+
		"PROJ-3 #11 — Bob, 2026-04-17\n"+
		`{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"ok"}]}]}`+"\n")
	testutil.True(t, api.IsRawADFDocument(commentADF))
}

// The text table flattens a body onto one line and escapes its pipes, which is
// why markdown and adf print blocks instead.
func TestList_BodyFormatTextIsDefault(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatCommentsServer(t)
	plain, _, err := runListCommand(t, server, false, "PROJ-3", "--max", "2")
	testutil.RequireNoError(t, err)
	text, _, err := runListCommand(t, server, false, "PROJ-3", "--max", "2", "--body-format", "text")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, text, plain)
	testutil.Equal(t, plain, "ID | AUTHOR | CREATED | BODY\n"+
		"10 | Jane Doe | 2026-04-16 | See PR 14 \\| a - done  \n"+
		"11 | Bob | 2026-04-17 | ok \n")
}

func TestList_BodyFormatIDWins(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatCommentsServer(t)
	out, _, err := runListCommand(t, server, true, "PROJ-3", "--max", "2", "--body-format", "markdown", "--fields", "ID")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, "10\n11\n")
}

func TestList_BodyFormatRejected(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown value", []string{"PROJ-3", "--body-format", "xhtml"}, `invalid body format "xhtml": must be text, markdown, or adf`},
		{"fields", []string{"PROJ-3", "--body-format", "markdown", "--fields", "ID,BODY"}, "--fields is only supported with --body-format text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server, calls := newBodyFormatCommentsServer(t)
			_, _, err := runListCommand(t, server, false, tt.args...)
			testutil.Error(t, err)
			testutil.Equal(t, err.Error(), tt.want)
			testutil.Equal(t, calls.Load(), int32(0))
		})
	}
}
