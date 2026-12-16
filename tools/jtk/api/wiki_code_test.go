package api

import (
	"strings"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

// codeTexts returns the text of every code block and code-marked text node
// under nodes, in document order.
func codeTexts(nodes []*ADFNode) []string {
	var out []string
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if n.Type == "codeBlock" {
			var b strings.Builder
			for _, c := range n.Content {
				b.WriteString(c.Text)
			}
			out = append(out, b.String())
			continue
		}
		for _, m := range n.Marks {
			if m.Type == "code" {
				out = append(out, n.Text)
				break
			}
		}
		out = append(out, codeTexts(n.Content)...)
	}
	return out
}

func TestIsWikiMarkup_IgnoresMarkdownCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "monospace braces in a code span", input: "Repro body: `${{ toJson(secrets) }}` end.", want: false},
		{name: "monospace braces in a fenced block", input: "```yaml\nenv:\n  ALL: ${{ toJson(secrets) }}\n```", want: false},
		{name: "fence inside a list item", input: "- step:\n  ```bash\n  echo ${{ github.sha }}\n  ```", want: false},
		{name: "wiki link shape in a code span", input: "Use `[text|url]` in wiki markup.", want: false},
		{name: "monospace outside code is still wiki", input: "Run {{make}} then `ls`.", want: true},
		{name: "wiki heading right after a fence", input: "```\ncode\n```\nh2. Title", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			testutil.Equal(t, IsWikiMarkup(tt.input), tt.want)
		})
	}
}

// Text inside code reaches Jira as written, whether the body is plain
// markdown or is detected as wiki markup and converted.
func TestMarkdownToADF_CodeKeepsItsText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "code span in markdown",
			input: "Repro body: `${{ toJson(secrets) }}` end.",
			want:  []string{"${{ toJson(secrets) }}"},
		},
		{
			name:  "fenced block in markdown",
			input: "Fence:\n\n```yaml\nenv:\n  ALL: ${{ toJson(secrets) }}\n  NAME: a -b- c\n```",
			want:  []string{"env:\n  ALL: ${{ toJson(secrets) }}\n  NAME: a -b- c"},
		},
		{
			name:  "markdown code in wiki text",
			input: "h2. Notes\n\nSet `${{ secrets.TOKEN }}` and `-x-`.\n\n```\n* item [a|b] !img.png!\nh1. not a heading\n```",
			want:  []string{"${{ secrets.TOKEN }}", "-x-", "* item [a|b] !img.png!\nh1. not a heading"},
		},
		{
			name:  "wiki code block",
			input: "h2. Notes\n\n{code:yaml}\nh1. x\n* item\nrun: {{ y }} -b- [a|b]\n{code}",
			want:  []string{"h1. x\n* item\nrun: {{ y }} -b- [a|b]"},
		},
		{
			name:  "wiki noformat block",
			input: "h2. Notes\n\n{noformat}\na +b+ ??c??\n{noformat}",
			want:  []string{"a +b+ ??c??"},
		},
		{
			name:  "wiki monospace",
			input: "h2. Notes\n\nRun {{a -b- [c|d]}} now.",
			want:  []string{"a -b- [c|d]"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			doc := MarkdownToADF(tt.input)
			testutil.NotNil(t, doc)
			testutil.Equal(t, codeTexts(doc.Content), tt.want)
		})
	}
}

// A code block inside {quote} stays inside the quote with its text intact.
func TestMarkdownToADF_CodeBlockInWikiQuote(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		"{quote}\nSee:\n{code}\na -b- c\n{code}\n{quote}",
		"{quote}\nSee:\n```\na -b- c\n```\n{quote}",
	} {
		doc := MarkdownToADF(input)
		testutil.NotNil(t, doc)
		testutil.Len(t, doc.Content, 1)
		testutil.Equal(t, doc.Content[0].Type, "blockquote")
		testutil.Equal(t, codeTexts(doc.Content[0].Content), []string{"a -b- c"})
	}
}

// Wiki markup on the line right after a fenced block still converts.
func TestMarkdownToADF_WikiLineAfterFence(t *testing.T) {
	t.Parallel()
	doc := MarkdownToADF("{{x}}\n\n```\ncode\n```\nh2. Title")
	testutil.NotNil(t, doc)
	testutil.Equal(t, codeTexts(doc.Content), []string{"x", "code"})
	last := doc.Content[len(doc.Content)-1]
	testutil.Equal(t, last.Type, "heading")
	testutil.Equal(t, last.Attrs["level"], 2)
}
