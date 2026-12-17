package text

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/open-cli-collective/atlassian-go/adf"
	"github.com/open-cli-collective/atlassian-go/testutil"

	"github.com/open-cli-collective/jira-ticket-cli/api"
)

// TestMarkdownBodyRoundTrip reads a description or comment body as
// --body-format markdown prints it and writes it back the way --description
// and --body do: escape sequences, then wiki detection and markdown. The
// document comes back, up to how its text is split into nodes.
//
// Printed Markdown holding \n, \t or \\ (the renderer writes \\ for a backslash
// before punctuation), or a Jira wiki pattern such as [a|b], {{x}} or a line
// starting "h1.", does not come back: the write side rewrites those before
// converting.
func TestMarkdownBodyRoundTrip(t *testing.T) {
	t.Parallel()
	corpus := map[string]string{
		"issue example": "[PROJ-2](https://example.atlassian.net/browse/PROJ-2) is a sub-task of **PROJ-1**.\n\n" +
			"## Acceptance criteria\n\n" +
			"1. The `events.paused` column is no longer read.\n" +
			"2. [PR 14](https://github.com/org/repo/pull/14) is merged.\n",
		"marks":          "a **b** *c* ~~d~~ `e` and **see [PR](https://x.y) now** and **run `make` now**\n",
		"lists":          "- a\n  - b\n    1. c\n- d\n\n3. three\n   - inner\n4. four\n",
		"list blocks":    "- item\n\n  second para\n\n  ```sh\n  ls -la\n  ```\n\n  > quoted\n",
		"quote and rule": "> quoted **text**\n>\n> second\n\n---\n\nafter\n",
		"code block":     "````md\n```go\nfmt.Println(1)\n```\n````\n",
		"table":          "| A | B |\n| --- | --- |\n| `a\\|b` | x\\|y |\n| [l](https://x.y) | **b** |\n",
		"escapes":        "2 \\* 3, \\_x\\_, \\[y\\](z), \\`tick\\`, AT\\&amp;T, \\<https://x.y>\n",
		"line starts":    "\\# not a heading\n\n\\- not a list\n\n1\\. not ordered\n\n\\> not a quote\n",
		"text as is":     "events_paused_at, List<String>, <ticket-key>, [WIP], signal~webapp~frontend\n",
	}
	for name, src := range corpus {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			want := adf.ToDocument(src)
			got := api.MarkdownToADF(InterpretEscapesUnlessRawADF(want.ToMarkdown()))
			testutil.Equal(t, joinedTextJSON(t, got), joinedTextJSON(t, want))
		})
	}
}

// joinedTextJSON encodes doc with adjacent text nodes of the same marks
// joined, which ADF reads as one run.
func joinedTextJSON(t *testing.T, doc *adf.Document) string {
	t.Helper()
	var join func(nodes []*adf.Node) []*adf.Node
	join = func(nodes []*adf.Node) []*adf.Node {
		var out []*adf.Node
		for _, n := range nodes {
			n.Content = join(n.Content)
			if last := len(out) - 1; last >= 0 && n.Type == "text" && out[last].Type == "text" && reflect.DeepEqual(out[last].Marks, n.Marks) {
				out[last].Text += n.Text
				continue
			}
			out = append(out, n)
		}
		return out
	}
	doc.Content = join(doc.Content)
	b, err := json.Marshal(doc)
	testutil.RequireNoError(t, err)
	return string(b)
}
