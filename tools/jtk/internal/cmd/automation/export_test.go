package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/open-cli-collective/cli-common/secretout"

	"github.com/open-cli-collective/atlassian-go/testutil"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
)

func TestRunExportFormatsJSONDeterministically(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		raw     string
		compact bool
		want    string
	}{
		{"pretty input defaults to pretty", "{\n    \"name\": \"rule\",\n    \"enabled\": true\n}", false, "{\n  \"name\": \"rule\",\n  \"enabled\": true\n}\n"},
		{"compact input defaults to pretty", `{"name":"rule","enabled":true}`, false, "{\n  \"name\": \"rule\",\n  \"enabled\": true\n}\n"},
		{"compact normalizes whitespace", " { \"name\" : \"rule\", \"enabled\" : true } ", true, `{"name":"rule","enabled":true}` + "\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := automationExportServer(tt.raw)
			defer server.Close()

			opts, stdout := exportTestOptions(t, server)
			testutil.RequireNoError(t, runExport(context.Background(), opts, "rule-1", tt.compact, secretout.Sink{}))
			if stdout.String() != tt.want {
				t.Fatalf("output mismatch:\n got %q\nwant %q", stdout.String(), tt.want)
			}
		})
	}
}

func TestRunExportMalformedJSONLeavesStdoutEmpty(t *testing.T) {
	t.Parallel()
	for _, compact := range []bool{false, true} {
		server := automationExportServer(`{"broken":`)
		opts, stdout := exportTestOptions(t, server)
		err := runExport(context.Background(), opts, "rule-1", compact, secretout.Sink{})
		server.Close()

		if err == nil {
			t.Fatalf("compact=%v: expected malformed JSON error", compact)
		}
		if stdout.Len() != 0 {
			t.Fatalf("compact=%v: stdout must stay empty, got %q", compact, stdout.String())
		}
	}
}

// Every secret in the fixture starts with dummySecret. Its webhook headers have
// the two shapes in Atlassian's "Importing an automation rule with a Send web
// request action" article; the other component values are made up.
const dummySecret = "dummy-secret"

func TestExportRedactsSecrets(t *testing.T) {
	t.Parallel()
	rule := readTestdata(t, "rule_with_secrets.json")

	for _, compact := range []bool{false, true} {
		stdout, stderr, err := export(t, rule, "--compact="+strconv.FormatBool(compact))
		testutil.RequireNoError(t, err)

		want := readTestdata(t, "rule_with_secrets.redacted.json")
		if compact {
			want = compactJSON(t, want)
		}
		testutil.Equal(t, stdout, want)
		testutil.NotContains(t, stderr, dummySecret)
		testutil.Contains(t, stderr, "Redacted 11 values")
		testutil.Contains(t, stderr, "jtk automation export rule-1 --to-file")
	}
}

func TestExportRevealPrintsTheRule(t *testing.T) {
	t.Parallel()
	rule := readTestdata(t, "rule_with_secrets.json")

	stdout, stderr, err := export(t, rule, "--reveal")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout, rule)
	testutil.Equal(t, stderr, "")
}

func TestExportToFileWritesTheRule(t *testing.T) {
	t.Parallel()
	rule := readTestdata(t, "rule_with_secrets.json")
	path := filepath.Join(t.TempDir(), "rule.json")

	stdout, stderr, err := export(t, rule, "--to-file", path)
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout, "")
	testutil.NotContains(t, stderr, dummySecret)
	testutil.Contains(t, stderr, path)

	written, err := os.ReadFile(path) //nolint:gosec // test reading known temp file
	testutil.RequireNoError(t, err)
	testutil.Equal(t, string(written), rule)
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		testutil.RequireNoError(t, err)
		testutil.Equal(t, info.Mode().Perm(), os.FileMode(0o600))
	}
}

func TestExportToCommandSendsTheRule(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("cat is not a Windows command")
	}
	rule := readTestdata(t, "rule_with_secrets.json")

	stdout, stderr, err := export(t, rule, "--to-command", "cat")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout, rule)
	testutil.NotContains(t, stderr, dummySecret)
}

func TestExportChecksTheDestinationFirst(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "rule.json")
	testutil.RequireNoError(t, os.WriteFile(path, nil, 0o600))

	opts := optionsThatMustNotCallJira(t)
	cmd := newExportCmd(opts)
	cmd.SetArgs([]string{"rule-1", "--to-file", path})
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	err := cmd.ExecuteContext(context.Background())
	testutil.True(t, errors.Is(err, secretout.ErrExists), fmt.Sprintf("got %v", err))
}

func TestExportWithoutSecretsIsUnchanged(t *testing.T) {
	t.Parallel()
	rule := readTestdata(t, "rule_without_secrets.json")

	for _, compact := range []bool{false, true} {
		want := rule
		if compact {
			want = compactJSON(t, rule)
		}
		stdout, stderr, err := export(t, rule, "--compact="+strconv.FormatBool(compact))
		testutil.RequireNoError(t, err)
		testutil.Equal(t, stdout, want)
		testutil.Equal(t, stderr, "")
	}
}

func export(t *testing.T, rule string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	server := automationExportServer(strings.TrimSuffix(rule, "\n"))
	defer server.Close()
	opts, out := exportTestOptions(t, server)
	errOut := &bytes.Buffer{}
	opts.Stderr = errOut

	cmd := newExportCmd(opts)
	cmd.SetArgs(append([]string{"rule-1"}, args...))
	err = cmd.ExecuteContext(context.Background())
	return out.String(), errOut.String(), err
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // test fixture
	testutil.RequireNoError(t, err)
	return string(data)
}

func compactJSON(t *testing.T, s string) string {
	t.Helper()
	var buf bytes.Buffer
	testutil.RequireNoError(t, json.Compact(&buf, []byte(s)))
	return buf.String() + "\n"
}

func optionsThatMustNotCallJira(t *testing.T) *root.Options {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	opts, _ := exportTestOptions(t, server)
	return opts
}

func automationExportServer(raw string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_edge/tenant_info" {
			_, _ = w.Write([]byte(`{"cloudId":"test-cloud"}`))
			return
		}
		_, _ = w.Write([]byte(raw))
	}))
}

func exportTestOptions(t *testing.T, server *httptest.Server) (*root.Options, *bytes.Buffer) {
	t.Helper()
	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "t@x.com", APIToken: "tok"})
	testutil.RequireNoError(t, err)
	stdout := &bytes.Buffer{}
	opts := &root.Options{Stdout: stdout, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)
	return opts, stdout
}
