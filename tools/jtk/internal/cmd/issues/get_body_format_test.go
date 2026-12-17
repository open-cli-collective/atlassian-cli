package issues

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

// bodyFormatADF is a description as Jira stores it, with a key order and an
// attribute the ADF types would not keep on re-encoding.
const bodyFormatADF = `{"version":1,"type":"doc","content":[{"type":"paragraph","attrs":{"localId":"p1"},"content":[{"type":"text","text":"PROJ-2","marks":[{"type":"link","attrs":{"href":"https://example.atlassian.net/browse/PROJ-2"}}]},{"type":"text","text":" is a sub-task of "},{"type":"text","text":"PROJ-1","marks":[{"type":"strong"}]},{"type":"text","text":"."}]}]}`

const bodyFormatHeader = "PROJ-3  Stop reading\n" +
	"Status: Open   Type: -   Priority: -   Points: -\n" +
	"Assignee: Unassigned   Updated: -\n" +
	"\n" +
	"Description:\n"

// newBodyFormatServer serves PROJ-3 with bodyFormatADF as its description and
// counts the requests it gets.
func newBodyFormatServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"10003","key":"PROJ-3","fields":{"summary":"Stop reading","status":{"name":"Open"},"description":` + bodyFormatADF + `}}`))
	}))
	t.Cleanup(server.Close)
	return server, &calls
}

func runGetCommand(t *testing.T, server *httptest.Server, idOnly bool, args ...string) (string, error) {
	t.Helper()
	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "e@x", APIToken: "t"})
	testutil.RequireNoError(t, err)
	var stdout bytes.Buffer
	opts := &root.Options{IDOnly: idOnly, Stdout: &stdout, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)
	cmd := newGetCmd(opts)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return stdout.String(), err
}

func TestGet_BodyFormatMarkdown(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatServer(t)
	out, err := runGetCommand(t, server, false, "PROJ-3", "--body-format", "markdown")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, bodyFormatHeader+"[PROJ-2](https://example.atlassian.net/browse/PROJ-2) is a sub-task of **PROJ-1**.\n")
}

func TestGet_BodyFormatADF(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatServer(t)
	out, err := runGetCommand(t, server, false, "PROJ-3", "--body-format", "adf")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, bodyFormatHeader+bodyFormatADF+"\n")
}

// The adf output is a raw ADF document that --description passes through.
func TestGet_BodyFormatADF_IsRawADFInput(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatServer(t)
	out, err := runGetCommand(t, server, false, "PROJ-3", "--body-format", "adf")
	testutil.RequireNoError(t, err)
	body := out[len(bodyFormatHeader) : len(out)-1]
	testutil.True(t, api.IsRawADFDocument(body))
}

func TestGet_BodyFormatTextIsDefault(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatServer(t)
	plain, err := runGetCommand(t, server, false, "PROJ-3")
	testutil.RequireNoError(t, err)
	text, err := runGetCommand(t, server, false, "PROJ-3", "--body-format", "text")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, text, plain)
	testutil.Equal(t, plain, bodyFormatHeader+"PROJ-2 is a sub-task of PROJ-1.\n\n")
}

func TestGet_BodyFormatIDWins(t *testing.T) {
	t.Parallel()
	server, _ := newBodyFormatServer(t)
	out, err := runGetCommand(t, server, true, "PROJ-3", "--body-format", "adf", "--fields", "Status", "--custom-fields")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, out, "PROJ-3\n")
}

func TestGet_BodyFormatRejected(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown value", []string{"PROJ-3", "--body-format", "html"}, `invalid body format "html": must be text, markdown, or adf`},
		{"unknown value with --id", []string{"PROJ-3", "--body-format", "md"}, `invalid body format "md": must be text, markdown, or adf`},
		{"several keys", []string{"PROJ-3", "PROJ-4", "--body-format", "markdown"}, "--body-format markdown is only supported with a single issue key"},
		{"fields", []string{"PROJ-3", "--body-format", "adf", "--fields", "Description"}, "--fields is only supported with --body-format text"},
		{"custom fields", []string{"PROJ-3", "--body-format", "markdown", "--custom-fields"}, "--custom-fields is only supported with --body-format text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server, calls := newBodyFormatServer(t)
			_, err := runGetCommand(t, server, tt.name == "unknown value with --id", tt.args...)
			testutil.Error(t, err)
			testutil.Equal(t, err.Error(), tt.want)
			testutil.Equal(t, calls.Load(), int32(0))
		})
	}
}
