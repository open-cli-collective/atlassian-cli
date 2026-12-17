package adf

import (
	"encoding/json"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

// roundTripCorpus is markdown whose nodes and marks ToDocument supports.
var roundTripCorpus = map[string]string{
	"issue example": "[PROJ-2](https://example.atlassian.net/browse/PROJ-2) is a sub-task of **PROJ-1**.\n\n" +
		"## Acceptance criteria\n\n" +
		"1. The `events.paused` column is no longer read.\n" +
		"2. [PR 14](https://github.com/org/repo/pull/14) is merged.\n",
	"headings":            "# H1\n\n## H2\n\n### H3 **bold**\n\n#### H4\n\n##### H5\n\n###### H6\n",
	"marks":               "a **b** *c* ~~d~~ `e` [f](https://x.y)\n",
	"nested marks":        "***both*** and **bold *em* bold** and ~~**struck bold**~~\n",
	"bold link":           "**[PROJ-1](https://x.y/1)**\n",
	"mark across link":    "**see [PR](https://x.y) now**\n",
	"marks inside link":   "[**x** y *z*](https://x.y)\n",
	"code in link":        "[`code`](https://x.y) and **[run `make`](https://x.y)**\n",
	"code in emphasis":    "**run `make` now** and *see `x`* and **[run `make`](https://x.y)**\n",
	"code with backticks": "`` a`b `` and `` `x `` and ```` ``` ````\n",
	"link destinations":   "[a](<https://x.y/a b>) and [b](https://x.y/a_(b)) and [c](https://x.y/?q=1&r=2)\n",
	"autolink":            "see <https://example.com/x>\n",
	"ordered start":       "3. three\n4. four\n",
	"nested lists":        "- a\n  - b\n    1. c\n- d\n",
	"ordered nested":      "1. one\n   - inner\n2. two\n",
	"wide ordered nested": "9. nine\n   - sub\n10. ten\n    - sub\n",
	"loose list":          "- a\n\n  second para\n- b\n",
	"code in list":        "- item\n\n  ```sh\n  ls -la\n    indented\n  ```\n",
	"quote in list":       "- item\n\n  > quoted\n",
	"list in quote":       "> - a\n> - b\n",
	"blockquote":          "> quoted **text**\n>\n> second\n",
	"code block":          "```go\nfmt.Println(\"x\")\n\n  indented\n```\n",
	"code block no lang":  "```\nplain\n```\n",
	"fence inside code":   "````md\n```\ninner\n```\n````\n",
	"table":               "| A | B |\n| --- | --- |\n| 1 | `two` |\n| [l](https://x.y) | **b** |\n",
	"pipes in table":      "| A | B |\n| --- | --- |\n| `a\\|b` | x\\|y |\n",
	"rule":                "a\n\n---\n\nb\n",
	"hard breaks":         "line one  \nline two **bold  \nbreak**\n",
	"escapes":             "2 \\* 3 and \\_x\\_ and \\[y\\](z) and a\\\\b and \\`tick\\`\n",
	"line starts":         "\\# not a heading\n\n\\- not a list\n\n\\+ not a list\n\n1\\. not ordered\n\n2\\) not ordered\n\n\\> not a quote\n\nline  \n\\===\n",
	"identifiers":         "events_paused_at column and snake_case_name\n",
	"html as text":        "List<String> is fine and <ticket-key> too\n",
	"entities":            "AT\\&amp;T and &copy; sign\n",
	"tildes":              "signal~webapp~frontend and \\~\\~not struck\\~\\~\n",
	"reference lookalike": "\\[note\\]: not a definition\n",
	"brackets":            "[WIP] fix and [ ] box\n",
}

func TestToMarkdown_RoundTrip(t *testing.T) {
	t.Parallel()
	for name, src := range roundTripCorpus {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			want := ToDocument(src)
			got := ToDocument(want.ToMarkdown())
			testutil.Equal(t, mustJSON(t, normalize(got)), mustJSON(t, normalize(want)))
		})
	}
}

// The issue's example prints as the markdown it was written from.
func TestToMarkdown_IssueExample(t *testing.T) {
	t.Parallel()
	src := roundTripCorpus["issue example"]
	testutil.Equal(t, ToDocument(src).ToMarkdown(), src)
}

func TestToMarkdown_Nodes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		adf  string
		want string
	}{
		{"empty document", `[]`, ""},
		{"heading level", `[{"type":"heading","attrs":{"level":3},"content":[{"type":"text","text":"H"}]}]`, "### H\n"},
		{"heading level clamped", `[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"H"}]}]`, "###### H\n"},
		{"ordered list order", `[{"type":"orderedList","attrs":{"order":4},"content":[` + item("four") + `,` + item("five") + `]}]`, "4. four\n5. five\n"},
		{"code block language", `[{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"x := 1"}]}]`, "```go\nx := 1\n```\n"},
		{"code block with fence", `[{"type":"codeBlock","content":[{"type":"text","text":"` + "```" + `"}]}]`, "````\n```\n````\n"},
		{"rule", `[{"type":"rule"}]`, "---\n"},
		{"blockquote", `[{"type":"blockquote","content":[` + para("a") + `,` + para("b") + `]}]`, "> a\n>\n> b\n"},
		{"empty paragraphs leave no gap", `[` + para("one") + `,{"type":"paragraph"},{"type":"paragraph","content":[]},` + para("two") + `]`, "one\n\ntwo\n"},
		{"list item paragraphs", `[{"type":"bulletList","content":[{"type":"listItem","content":[` + para("a") + `,` + para("b") + `]}]}]`, "- a\n\n  b\n"},
		{"empty list item", `[{"type":"bulletList","content":[{"type":"listItem","content":[]}]}]`, "-\n"},
		{
			"table without header row, multi-block cells and pipes",
			`[{"type":"table","content":[{"type":"tableRow","content":[` +
				`{"type":"tableCell","content":[` + para("a|b") + `]},` +
				`{"type":"tableCell","content":[` + para("first") + `,` + para("second") + `]}]},` +
				`{"type":"tableRow","content":[` +
				`{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"x"},{"type":"hardBreak"},{"type":"text","text":"y"}]}]},` +
				`{"type":"tableCell","content":[{"type":"bulletList","content":[` + item("li") + `]}]}]}]}]`,
			"| a\\|b | first second |\n|------|--------------|\n| x y  | - li         |\n",
		},
		{"panel prints its content", `[{"type":"panel","attrs":{"panelType":"info"},"content":[` + para("note") + `]}]`, "note\n"},
		{"expand prints its content", `[{"type":"expand","attrs":{"title":"T"},"content":[` + para("hidden") + `]}]`, "hidden\n"},
		{"block card prints its URL", `[{"type":"blockCard","attrs":{"url":"https://x.y/c"}}]`, "<https://x.y/c>\n"},
		{"media prints nothing", `[{"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"m"}}]},` + para("after") + `]`, "after\n"},
		{"extension prints nothing", `[{"type":"extension","attrs":{"extensionKey":"k"}},` + para("after") + `]`, "after\n"},
		{"bodied extension prints its content", `[{"type":"bodiedExtension","attrs":{"extensionKey":"k"},"content":[` + para("body") + `]}]`, "body\n"},
		{
			"task list prints its items as paragraphs",
			`[{"type":"taskList","content":[{"type":"taskItem","attrs":{"state":"TODO"},"content":[{"type":"text","text":"do "},{"type":"text","text":"it","marks":[{"type":"strong"}]}]}]}]`,
			"do **it**\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			testutil.Equal(t, doc(t, tt.adf).ToMarkdown(), tt.want)
		})
	}
}

func TestToMarkdown_Inline(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		inline string
		want   string
	}{
		{"strong", textNode("b", `{"type":"strong"}`), "**b**"},
		{"em", textNode("i", `{"type":"em"}`), "*i*"},
		{"strike", textNode("s", `{"type":"strike"}`), "~~s~~"},
		{"code", textNode("c", `{"type":"code"}`), "`c`"},
		{"code with backtick", textNode("a`b", `{"type":"code"}`), "``a`b``"},
		{"code starting with backtick", textNode("`a", `{"type":"code"}`), "`` `a ``"},
		{"link", textNode("l", `{"type":"link","attrs":{"href":"https://x.y"}}`), "[l](https://x.y)"},
		{"link with space", textNode("l", `{"type":"link","attrs":{"href":"https://x.y/a b"}}`), "[l](<https://x.y/a b>)"},
		{"link without href", textNode("l", `{"type":"link","attrs":{}}`), "l"},
		{"link around code", textNode("c", `{"type":"link","attrs":{"href":"https://x.y"}}`, `{"type":"code"}`), "[`c`](https://x.y)"},
		{"marks nest in order", textNode("x", `{"type":"strong"}`, `{"type":"link","attrs":{"href":"https://x.y"}}`), "**[x](https://x.y)**"},
		{"marks nest in editor order", textNode("x", `{"type":"link","attrs":{"href":"https://x.y"}}`, `{"type":"strong"}`), "[**x**](https://x.y)"},
		{
			"mark across nodes opens once",
			textNode("see ", `{"type":"strong"}`) + `,` + textNode("PR", `{"type":"strong"}`, `{"type":"link","attrs":{"href":"https://x.y"}}`) + `,` + textNode(" now", `{"type":"strong"}`),
			"**see [PR](https://x.y) now**",
		},
		{
			"code inside a bold run",
			textNode("run ", `{"type":"strong"}`) + `,` + textNode("make", `{"type":"code"}`) + `,` + textNode(" now", `{"type":"strong"}`),
			"**run `make` now**",
		},
		{"code after a bold run", textNode("run", `{"type":"strong"}`) + `,` + textNode(" ") + `,` + textNode("make", `{"type":"code"}`), "**run** `make`"},
		{"spaces move outside emphasis", textNode("see ", `{"type":"strong"}`) + `,` + textNode("now") + `,` + textNode(" it ", `{"type":"em"}`) + `,` + textNode("end"), "**see** now *it* end"},
		{"spaces stay inside code", textNode(" a ", `{"type":"code"}`), "`  a  `"},
		{"unsupported marks dropped", textNode("u", `{"type":"underline"}`) + `,` + textNode("c", `{"type":"textColor","attrs":{"color":"#f00"}}`) + `,` + textNode("2", `{"type":"subsup","attrs":{"type":"sub"}}`), "uc2"},
		{"hard break", textNode("a") + `,{"type":"hardBreak"},` + textNode("b"), "a  \nb"},
		{"hard break inside a mark", textNode("a", `{"type":"strong"}`) + `,{"type":"hardBreak"},` + textNode("b", `{"type":"strong"}`), "**a**  \n**b**"},
		{"mention", `{"type":"mention","attrs":{"id":"1","text":"@Jane Doe"}}`, "@Jane Doe"},
		{"emoji", `{"type":"emoji","attrs":{"shortName":":smile:","text":"😄"}}`, ":smile:"},
		{"status", `{"type":"status","attrs":{"text":"IN PROGRESS","color":"blue"}}`, "IN PROGRESS"},
		{"date", `{"type":"date","attrs":{"timestamp":"1767225600000"}}`, "2026-01-01"},
		{"inline card", `{"type":"inlineCard","attrs":{"url":"https://x.y/browse/P-1"}}`, "<https://x.y/browse/P-1>"},
		{"escapes emphasis and code", textNode("2 * 3 `x` _y_"), "2 \\* 3 \\`x\\` \\_y\\_"},
		{"keeps intraword underscore", textNode("snake_case"), "snake_case"},
		{"escapes link syntax", textNode("[a](b) and [c][d] and [e]: f"), "[a\\](b) and [c\\][d] and [e\\]: f"},
		{"keeps plain brackets", textNode("[WIP] done"), "[WIP] done"},
		{"escapes autolink", textNode("<https://x.y> and <a@b.c>"), "\\<https://x.y> and \\<a@b.c>"},
		{"keeps tag-like text", textNode("List<String>"), "List<String>"},
		{"escapes entity", textNode("AT&amp;T & co"), "AT\\&amp;T & co"},
		{"escapes backslash before punctuation", textNode(`a\*b c\d e\`), `a\\\*b c\d e\\`},
		{"escapes double tilde", textNode("~~x~~ a~b"), "\\~\\~x\\~\\~ a~b"},
		{"escapes heading at line start", textNode("# x"), "\\# x"},
		{"escapes quote at line start", textNode("> x"), "\\> x"},
		{"escapes bullet at line start", textNode("- x"), "\\- x"},
		{"escapes plus at line start", textNode("+ x"), "\\+ x"},
		{"escapes ordered marker at line start", textNode("12) x"), "12\\) x"},
		{"keeps dash inside a line", textNode("a - b # c > d"), "a - b # c > d"},
		{"escapes setext underline after break", textNode("a") + `,{"type":"hardBreak"},` + textNode("==="), "a  \n\\==="},
		{"escapes rule after break", textNode("a") + `,{"type":"hardBreak"},` + textNode("---"), "a  \n\\---"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := doc(t, `[{"type":"paragraph","content":[`+tt.inline+`]}]`).ToMarkdown()
			testutil.Equal(t, got, tt.want+"\n")
		})
	}
}

func TestMarkdownRenderer_Block(t *testing.T) {
	t.Parallel()
	r := MarkdownRenderer{Block: func(node *Node, renderBlocks func([]*Node) string) (string, bool) {
		if node.Type != "panel" {
			return "", false
		}
		return "[PANEL]\n" + renderBlocks(node.Content) + "\n[/PANEL]", true
	}}
	d := doc(t, `[{"type":"panel","content":[`+para("a")+`,`+para("b")+`]},`+para("c")+`]`)
	testutil.Equal(t, r.Render(d), "[PANEL]\na\n\nb\n[/PANEL]\n\nc\n")
}

// normalize joins adjacent text nodes with the same marks, which ADF reads as
// one run: ToDocument splits text at characters it tried as delimiters, so
// "\\[y" and "[y" give different splits of the same text.
func normalize(d *Document) *Document {
	var walk func(nodes []*Node) []*Node
	walk = func(nodes []*Node) []*Node {
		nodes = mergeText(nodes)
		for _, n := range nodes {
			n.Content = walk(n.Content)
		}
		return nodes
	}
	d.Content = walk(d.Content)
	return d
}

func doc(t *testing.T, content string) *Document {
	t.Helper()
	var d Document
	testutil.RequireNoError(t, json.Unmarshal([]byte(`{"type":"doc","version":1,"content":`+content+`}`), &d))
	return &d
}

func para(s string) string {
	return `{"type":"paragraph","content":[` + textNode(s) + `]}`
}

func item(s string) string {
	return `{"type":"listItem","content":[` + para(s) + `]}`
}

func textNode(s string, marks ...string) string {
	b, _ := json.Marshal(s)
	if len(marks) == 0 {
		return `{"type":"text","text":` + string(b) + `}`
	}
	m := marks[0]
	for _, more := range marks[1:] {
		m += "," + more
	}
	return `{"type":"text","text":` + string(b) + `,"marks":[` + m + `]}`
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	testutil.RequireNoError(t, err)
	return string(b)
}
