package comments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/open-cli-collective/atlassian-go/prompt"
	"github.com/open-cli-collective/atlassian-go/testutil"

	"github.com/open-cli-collective/jira-ticket-cli/api"
	"github.com/open-cli-collective/jira-ticket-cli/internal/cmd/root"
)

func TestNewListCmd(t *testing.T) {
	t.Parallel()
	opts := &root.Options{}
	cmd := newListCmd(opts)

	testutil.Equal(t, cmd.Use, "list <issue-key>")

	if cmd.Flags().Lookup("no-truncate") != nil {
		t.Fatal("deprecated --no-truncate flag must be removed")
	}

	// Check that max flag exists
	maxFlag := cmd.Flags().Lookup("max")
	testutil.NotNil(t, maxFlag)
	testutil.Equal(t, maxFlag.DefValue, "50")

	// Check that fields flag exists
	fieldsFlag := cmd.Flags().Lookup("fields")
	testutil.NotNil(t, fieldsFlag)
	testutil.Equal(t, fieldsFlag.DefValue, "")

	nextPageTokenFlag := cmd.Flags().Lookup("next-page-token")
	testutil.NotNil(t, nextPageTokenFlag)
	testutil.Equal(t, nextPageTokenFlag.DefValue, "")
}

func TestListRejectsNonPositiveMax(t *testing.T) {
	for _, maxResults := range []string{"0", "-1"} {
		cmd := newListCmd(&root.Options{})
		cmd.SetArgs([]string{"TEST-1", "--max", maxResults})
		err := cmd.Execute()
		testutil.Error(t, err)
		testutil.Contains(t, err.Error(), "--max must be greater than zero")
	}
}

func newTestCommentsServer(_ *testing.T, comments []api.Comment) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := api.CommentsResponse{
			StartAt:    0,
			MaxResults: 50,
			Total:      len(comments),
			Comments:   comments,
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
}

func TestRunList_TruncatesCommentBody(t *testing.T) {
	t.Parallel()
	longText := strings.Repeat("B", 200)
	comments := []api.Comment{
		{
			ID:     "1",
			Author: api.User{DisplayName: "Alice"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{
						Type: "paragraph",
						Content: []*api.ADFNode{
							{Type: "text", Text: longText},
						},
					},
				},
			},
			Created: "2024-01-15T10:00:00.000Z",
		},
	}

	server := newTestCommentsServer(t, comments)
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{
		Stdout: &stdout,
		Stderr: &bytes.Buffer{},
	}
	opts.SetAPIClient(client)

	err = runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	output := stdout.String()
	testutil.Contains(t, output, "Alice")
	testutil.Contains(t, output, "...")
	testutil.NotContains(t, output, longText)
}

func TestRunList_FullCommentBody(t *testing.T) {
	t.Parallel()
	longText := strings.Repeat("B", 200)
	comments := []api.Comment{
		{
			ID:     "1",
			Author: api.User{DisplayName: "Alice"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{
						Type: "paragraph",
						Content: []*api.ADFNode{
							{Type: "text", Text: longText},
						},
					},
				},
			},
			Created: "2024-01-15T10:00:00.000Z",
		},
	}

	server := newTestCommentsServer(t, comments)
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{
		Stdout: &stdout,
		Stderr: &bytes.Buffer{},
	}
	opts.SetAPIClient(client)

	err = runList(context.Background(), opts, "TEST-1", 50, "", true, "")
	testutil.RequireNoError(t, err)

	output := stdout.String()
	testutil.Contains(t, output, longText)
	testutil.NotContains(t, output, "[truncated")
	testutil.Contains(t, output, "ID | AUTHOR | CREATED | BODY")
}

// TestNewListCmd_FullTextRoutesFromRoot verifies that --fulltext on the root
// Options flows through the RunE wrapper to disable truncation.
func TestNewListCmd_FullTextRoutesFromRoot(t *testing.T) {
	t.Parallel()
	longText := strings.Repeat("B", 200)
	comments := []api.Comment{
		{
			ID:     "1",
			Author: api.User{DisplayName: "Alice"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{
						Type: "paragraph",
						Content: []*api.ADFNode{
							{Type: "text", Text: longText},
						},
					},
				},
			},
			Created: "2024-01-15T10:00:00.000Z",
		},
	}

	server := newTestCommentsServer(t, comments)
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{
		FullText: true,
		Stdout:   &stdout,
		Stderr:   &bytes.Buffer{},
	}
	opts.SetAPIClient(client)

	cmd := newListCmd(opts)
	cmd.SetArgs([]string{"TEST-1"})
	testutil.RequireNoError(t, cmd.Execute())

	output := stdout.String()
	testutil.Contains(t, output, longText)
	testutil.NotContains(t, output, "[truncated")
}

func TestRunList_ShortCommentNotTruncated(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{
		{
			ID:     "1",
			Author: api.User{DisplayName: "Bob"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{
						Type: "paragraph",
						Content: []*api.ADFNode{
							{Type: "text", Text: "Short comment"},
						},
					},
				},
			},
			Created: "2024-01-15T10:00:00.000Z",
		},
	}

	server := newTestCommentsServer(t, comments)
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{
		Stdout: &stdout,
		Stderr: &bytes.Buffer{},
	}
	opts.SetAPIClient(client)

	err = runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	output := stdout.String()
	testutil.Contains(t, output, "Short comment")
	testutil.NotContains(t, output, "[truncated")
}

func TestRunList_NoComments(t *testing.T) {
	t.Parallel()
	server := newTestCommentsServer(t, []api.Comment{})
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout, stderr bytes.Buffer
	opts := &root.Options{
		Stdout: &stdout,
		Stderr: &stderr,
	}
	opts.SetAPIClient(client)

	err = runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	combined := stdout.String() + stderr.String()
	testutil.Contains(t, combined, "No comments")
}

func commentsServerWithTotal(comments []api.Comment, total int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response := api.CommentsResponse{
			StartAt:    0,
			MaxResults: 50,
			Total:      total,
			Comments:   comments,
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
}

func plainComment(id, author, text string) api.Comment {
	return api.Comment{
		ID:     id,
		Author: api.User{DisplayName: author},
		Body: &api.ADFDocument{
			Type: "doc", Version: 1,
			Content: []*api.ADFNode{
				{Type: "paragraph", Content: []*api.ADFNode{{Type: "text", Text: text}}},
			},
		},
		Created: "2024-01-15T10:00:00.000Z",
	}
}

func newCommentsOpts(t *testing.T, server *httptest.Server) (*root.Options, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "e@x", APIToken: "t"})
	testutil.RequireNoError(t, err)
	var stdout, stderr bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &stderr}
	opts.SetAPIClient(client)
	return opts, &stdout, &stderr
}

func TestRunList_FullTextRemainsTable(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{
		plainComment("11", "Alice", "First comment body"),
		plainComment("22", "Bob", "Second comment body"),
	}
	server := commentsServerWithTotal(comments, 2)
	defer server.Close()

	opts, stdout, _ := newCommentsOpts(t, server)
	err := runList(context.Background(), opts, "TEST-1", 50, "", true, "")
	testutil.RequireNoError(t, err)

	out := stdout.String()
	testutil.Contains(t, out, "ID | AUTHOR | CREATED | BODY")
	testutil.NotContains(t, out, "ID:")
	testutil.Contains(t, out, "First comment body")
	testutil.Contains(t, out, "Second comment body")
}

func TestRunList_FullTextPaginationOnStderr(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{plainComment("1", "Alice", "hello")}
	// Total=5 means there are more pages after this one.
	server := commentsServerWithTotal(comments, 5)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	err := runList(context.Background(), opts, "TEST-1", 1, "", true, "")
	testutil.RequireNoError(t, err)

	if strings.Contains(stdout.String(), "More results available") {
		t.Errorf("pagination hint should not appear on stdout: %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "More results available") {
		t.Errorf("pagination hint should appear on stderr: %q", stderr.String())
	}
}

func TestRunList_IDOnlyEmitsIDsOnePerLine(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{
		plainComment("11", "Alice", "first"),
		plainComment("22", "Bob", "second"),
	}
	server := commentsServerWithTotal(comments, 2)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	opts.IDOnly = true
	err := runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	want := "11\n22\n"
	if stdout.String() != want {
		t.Errorf("stdout:\ngot:  %q\nwant: %q", stdout.String(), want)
	}
	if stderr.String() != "" {
		t.Errorf("stderr should be empty, got: %q", stderr.String())
	}
}

func TestRunList_IDOnlyWithMoreResultsAppendsContinuation(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{plainComment("1", "Alice", "a")}
	server := commentsServerWithTotal(comments, 5)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	opts.IDOnly = true
	err := runList(context.Background(), opts, "TEST-1", 1, "", false, "")
	testutil.RequireNoError(t, err)

	want := "1\n"
	if stdout.String() != want {
		t.Errorf("stdout:\ngot:  %q\nwant: %q", stdout.String(), want)
	}
	testutil.Equal(t, "More results available (next: 1)\n", stderr.String())
}

func TestRunList_ContinuationFetchesFollowUpPage(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := r.URL.Query().Get("startAt")
		call := calls.Add(1)
		if (call == 1 && start != "") || (call == 2 && start != "1") {
			t.Errorf("request %d startAt = %q", call, start)
		}
		comment := plainComment("1", "Alice", "first")
		startAt := 0
		if start == "1" {
			comment = plainComment("2", "Bob", "second")
			startAt = 1
		}
		_ = json.NewEncoder(w).Encode(api.CommentsResponse{
			StartAt: startAt, MaxResults: 1, Total: 2, Comments: []api.Comment{comment},
		})
	}))
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	testutil.RequireNoError(t, runList(context.Background(), opts, "TEST-1", 1, "", false, ""))
	testutil.Contains(t, stdout.String(), "1 | Alice")
	testutil.Equal(t, "More results available (next: 1)\n", stderr.String())

	stdout.Reset()
	stderr.Reset()
	testutil.RequireNoError(t, runList(context.Background(), opts, "TEST-1", 1, "1", false, ""))
	testutil.Contains(t, stdout.String(), "2 | Bob")
	testutil.Equal(t, "", stderr.String())
	testutil.Equal(t, int32(2), calls.Load())
}

func TestRunList_EmptyNeverEmitsSpuriousPaginationHint(t *testing.T) {
	t.Parallel()
	// Even when the API reports Total>0, an empty page means we cannot
	// meaningfully continue paging (no cursor advances). commentsHasMore's
	// got==0 guard ensures the pagination hint is NOT emitted — no false
	// "there are more" signal on stdout or stderr.
	server := commentsServerWithTotal(nil, 5)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	err := runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	if strings.Contains(stdout.String(), "More results available") {
		t.Errorf("pagination hint should NOT appear for empty page; got stdout=%q", stdout.String())
	}
	if strings.Contains(stderr.String(), "More results available") {
		t.Errorf("pagination hint should NOT appear on stderr either; got stderr=%q", stderr.String())
	}
}

func TestRunList_EmptyWithIDOnly_EmitsNothing(t *testing.T) {
	t.Parallel()
	server := commentsServerWithTotal(nil, 0)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	opts.IDOnly = true
	err := runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	if stdout.String() != "" {
		t.Errorf("stdout should be empty under --id with zero comments, got: %q", stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("stderr should be empty, got: %q", stderr.String())
	}
}

func TestRunList_EmptyDefaultGoesToStdout(t *testing.T) {
	t.Parallel()
	server := commentsServerWithTotal(nil, 0)
	defer server.Close()

	opts, stdout, stderr := newCommentsOpts(t, server)
	err := runList(context.Background(), opts, "TEST-1", 50, "", false, "")
	testutil.RequireNoError(t, err)

	if !strings.Contains(stdout.String(), "No comments on TEST-1") {
		t.Errorf("expected 'No comments on TEST-1' on stdout, got: %q", stdout.String())
	}
	if stderr.String() != "" {
		t.Errorf("stderr should be empty, got: %q", stderr.String())
	}
}

func TestCommentsHasMore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                        string
		total, startAt, got, maxRes int
		want                        bool
	}{
		{"total exceeds page", 10, 0, 5, 5, true},
		{"total reached", 5, 0, 5, 5, false},
		{"total zero and full page (heuristic true)", 0, 0, 5, 5, true},
		{"total zero and partial page", 0, 0, 3, 5, false},
		{"later page, more remain", 20, 10, 5, 5, true},
		{"empty page, total zero (no more)", 0, 0, 0, 5, false},
		{"empty page, total nonzero (no more)", 10, 10, 0, 5, false},
		{"degenerate all-zeros", 0, 0, 0, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := commentsHasMore(tc.total, tc.startAt, tc.got, tc.maxRes)
			if got != tc.want {
				t.Errorf("commentsHasMore(total=%d startAt=%d got=%d maxRes=%d) = %v, want %v",
					tc.total, tc.startAt, tc.got, tc.maxRes, got, tc.want)
			}
		})
	}
}

func TestRunList_MultipleCommentsFullMode(t *testing.T) {
	t.Parallel()
	comments := []api.Comment{
		{
			ID:     "1",
			Author: api.User{DisplayName: "Alice"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{Type: "paragraph", Content: []*api.ADFNode{{Type: "text", Text: "First comment"}}},
				},
			},
			Created: "2024-01-15T10:00:00.000Z",
		},
		{
			ID:     "2",
			Author: api.User{DisplayName: "Bob"},
			Body: &api.ADFDocument{
				Type:    "doc",
				Version: 1,
				Content: []*api.ADFNode{
					{Type: "paragraph", Content: []*api.ADFNode{{Type: "text", Text: "Second comment"}}},
				},
			},
			Created: "2024-01-16T10:00:00.000Z",
		},
	}

	server := newTestCommentsServer(t, comments)
	defer server.Close()

	client, err := api.New(api.ClientConfig{
		URL:      server.URL,
		Email:    "test@example.com",
		APIToken: "token",
	})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{
		Stdout: &stdout,
		Stderr: &bytes.Buffer{},
	}
	opts.SetAPIClient(client)

	err = runList(context.Background(), opts, "TEST-1", 50, "", true, "")
	testutil.RequireNoError(t, err)

	output := stdout.String()
	testutil.Contains(t, output, "First comment")
	testutil.Contains(t, output, "Second comment")
	testutil.Contains(t, output, "ID | AUTHOR | CREATED | BODY")
}

func TestRunAdd_IDOnly(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(api.Comment{
				ID:     "21276",
				Author: api.User{DisplayName: "Alice"},
			})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}, IDOnly: true}
	opts.SetAPIClient(client)

	err = runAdd(context.Background(), opts, "TEST-1", "test body")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout.String(), "21276\n")
}

// TestRunAdd_RawADFBodyPassthrough verifies that a --body value which is
// itself a JSON-encoded ADF document is sent to the API as a structured ADF
// object, preserved exactly — including an inlineCard node the markdown
// converter has no syntax to produce, and a text node whose JSON source
// contains an escaped "\n". The latter proves body escape handling (meant
// for markdown convenience) does not run ahead of raw-ADF detection and
// corrupt the JSON before it's parsed. See #484.
func TestRunAdd_RawADFBodyPassthrough(t *testing.T) {
	t.Parallel()
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			capturedBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(api.Comment{
				ID:     "21276",
				Author: api.User{DisplayName: "Alice"},
			})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	rawADF := `{
		"type": "doc",
		"version": 1,
		"content": [
			{
				"type": "paragraph",
				"content": [
					{"type": "text", "text": "Line one\nLine two"},
					{"type": "inlineCard", "attrs": {"url": "https://example.com/doc"}}
				]
			}
		]
	}`

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)

	err = runAdd(context.Background(), opts, "TEST-1", rawADF)
	testutil.RequireNoError(t, err)

	testutil.NotEmpty(t, capturedBody)

	var reqBody map[string]any
	err = json.Unmarshal(capturedBody, &reqBody)
	testutil.RequireNoError(t, err)

	body := reqBody["body"].(map[string]any)
	testutil.Equal(t, body["type"], "doc")

	content := body["content"].([]any)
	testutil.Len(t, content, 1)
	para := content[0].(map[string]any)
	paraContent := para["content"].([]any)
	testutil.Len(t, paraContent, 2)

	textNode := paraContent[0].(map[string]any)
	testutil.Equal(t, textNode["type"], "text")
	// The escaped "\n" from the JSON source decodes to a real newline via
	// ordinary JSON unmarshaling — it must not be pre-mangled by
	// text.InterpretEscapesUnlessRawADF before the raw-ADF detector and
	// parser ever see the JSON.
	testutil.Equal(t, textNode["text"], "Line one\nLine two")

	cardNode := paraContent[1].(map[string]any)
	testutil.Equal(t, cardNode["type"], "inlineCard")
	cardAttrs := cardNode["attrs"].(map[string]any)
	testutil.Equal(t, cardAttrs["url"], "https://example.com/doc")
}

func TestRunAdd_PostState(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(api.Comment{
				ID:      "21276",
				Author:  api.User{DisplayName: "Alice"},
				Created: "2024-06-15T10:00:00Z",
			})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)

	err = runAdd(context.Background(), opts, "TEST-1", "test body")
	testutil.RequireNoError(t, err)
	testutil.Contains(t, stdout.String(), "TEST-1 #21276")
	testutil.Contains(t, stdout.String(), "Alice")
}

func TestRunDelete_TextConfirmation(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout, stderr bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &stderr}
	opts.SetAPIClient(client)

	err = runDelete(context.Background(), opts, "PROJ-1", "12345")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout.String(), "Deleted comment 12345 from PROJ-1\n")
	testutil.Equal(t, stderr.String(), "")
}

func TestRunDelete_EmitsText(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout, stderr bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &stderr}
	opts.SetAPIClient(client)

	err = runDelete(context.Background(), opts, "PROJ-1", "12345")
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout.String(), "Deleted comment 12345 from PROJ-1\n")
	testutil.Equal(t, stderr.String(), "")
}

func TestNewUpdateCmd_RequiresBodyAndTwoArgs(t *testing.T) {
	t.Parallel()
	cmd := newUpdateCmd(&root.Options{})
	testutil.Equal(t, cmd.Use, "update <issue-key> <comment-id>")
	testutil.Error(t, cmd.Args(cmd, []string{"PROJ-1"}))
	testutil.NoError(t, cmd.Args(cmd, []string{"PROJ-1", "10001"}))

	flag := cmd.Flags().Lookup("body")
	testutil.NotNil(t, flag)
	testutil.Equal(t, flag.Shorthand, "b")

	force := cmd.Flags().Lookup("force")
	testutil.NotNil(t, force)
	testutil.Equal(t, force.Shorthand, "")

	cmd.SetArgs([]string{"PROJ-1", "10001"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	err := cmd.Execute()
	testutil.Error(t, err)
	testutil.Contains(t, err.Error(), `required flag(s) "body" not set`)
}

func TestRunUpdate_PostState(t *testing.T) {
	t.Parallel()
	var method, path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		_ = json.NewEncoder(w).Encode(api.Comment{
			ID:      "10001",
			Author:  api.User{DisplayName: "Alice"},
			Created: "2024-06-15T10:00:00Z",
		})
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", true)
	testutil.RequireNoError(t, err)
	testutil.Equal(t, method, http.MethodPut)
	testutil.Equal(t, path, "/rest/api/3/issue/PROJ-1/comment/10001")
	testutil.Contains(t, stdout.String(), "PROJ-1 #10001")
	testutil.Contains(t, stdout.String(), "Alice")
}

func TestRunUpdate_IDOnly(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(api.Comment{ID: "10001"})
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}, IDOnly: true}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", true)
	testutil.RequireNoError(t, err)
	testutil.Equal(t, stdout.String(), "10001\n")
}

// TestRunUpdate_RawADFBodyPassthrough mirrors TestRunAdd_RawADFBodyPassthrough:
// a raw ADF --body, including an escaped "\n" and an inlineCard, must reach
// the API unmodified.
func TestRunUpdate_RawADFBodyPassthrough(t *testing.T) {
	t.Parallel()
	var capturedBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedBody, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(api.Comment{ID: "10001"})
	}))
	defer server.Close()

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	rawADF := `{"type":"doc","version":1,"content":[{"type":"paragraph","content":[` +
		`{"type":"text","text":"Line one\nLine two"},` +
		`{"type":"inlineCard","attrs":{"url":"https://example.com/doc"}}]}]}`

	opts := &root.Options{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", rawADF, true)
	testutil.RequireNoError(t, err)

	var req map[string]any
	testutil.RequireNoError(t, json.Unmarshal(capturedBody, &req))
	para := req["body"].(map[string]any)["content"].([]any)[0].(map[string]any)
	nodes := para["content"].([]any)
	testutil.Len(t, nodes, 2)
	testutil.Equal(t, nodes[0].(map[string]any)["text"], "Line one\nLine two")
	testutil.Equal(t, nodes[1].(map[string]any)["type"], "inlineCard")
}

func newUpdateTestServer(t *testing.T, calls *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(api.Comment{ID: "10001", Author: api.User{DisplayName: "Alice"}})
	}))
	t.Cleanup(server.Close)
	return server
}

func TestRunUpdate_PromptDeclined_DoesNotWrite(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := newUpdateTestServer(t, &calls)

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout, stderr bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &stderr, Stdin: strings.NewReader("n\n")}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", false)
	testutil.RequireNoError(t, err)
	testutil.Equal(t, calls.Load(), int32(0))
	testutil.Contains(t, stderr.String(), "replace the body of comment 10001 on PROJ-1")
	testutil.Equal(t, stdout.String(), "Update cancelled.\n")
}

func TestRunUpdate_PromptConfirmed_Writes(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := newUpdateTestServer(t, &calls)

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &bytes.Buffer{}, Stdin: strings.NewReader("y\n")}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", false)
	testutil.RequireNoError(t, err)
	testutil.Equal(t, calls.Load(), int32(1))
	testutil.Contains(t, stdout.String(), "PROJ-1 #10001")
}

func TestRunUpdate_NonInteractiveWithoutForce_FailsWithoutWriting(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := newUpdateTestServer(t, &calls)

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stderr bytes.Buffer
	opts := &root.Options{Stdout: &bytes.Buffer{}, Stderr: &stderr, Stdin: strings.NewReader(""), NonInteractive: true}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", false)
	testutil.Error(t, err)
	testutil.True(t, errors.Is(err, prompt.ErrConfirmationRequired))
	testutil.Equal(t, calls.Load(), int32(0))
	testutil.Equal(t, stderr.String(), "")
}

// An agent's stdin is a pipe: update must fail before writing instead of
// reading the pipe, which hung or read end-of-input as "no" and exited 0.
func TestRunUpdate_StdinNotTerminalWithoutForce_FailsWithoutWriting(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := newUpdateTestServer(t, &calls)

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	var stdout, stderr bytes.Buffer
	opts := &root.Options{Stdout: &stdout, Stderr: &stderr, Stdin: testutil.PipeStdin(t, "y\n")}
	opts.SetAPIClient(client)

	err = runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", false)
	testutil.True(t, errors.Is(err, prompt.ErrNoTerminal))
	testutil.Equal(t, calls.Load(), int32(0))
	testutil.Equal(t, stdout.String(), "")
	testutil.Equal(t, stderr.String(), "")
}

func TestRunUpdate_StdinNotTerminalWithForce_Updates(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := newUpdateTestServer(t, &calls)

	client, err := api.New(api.ClientConfig{URL: server.URL, Email: "test@test.com", APIToken: "token"})
	testutil.RequireNoError(t, err)

	opts := &root.Options{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}, Stdin: testutil.PipeStdin(t, "")}
	opts.SetAPIClient(client)

	testutil.RequireNoError(t, runUpdate(context.Background(), opts, "PROJ-1", "10001", "Corrected text", true))
	testutil.Equal(t, calls.Load(), int32(1))
}
