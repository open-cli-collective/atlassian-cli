package adf

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

func TestToJSON_Paragraph(t *testing.T) {
	t.Parallel()
	input := "Hello world"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.Equal(t, doc.Type, "doc")
	testutil.Equal(t, doc.Version, 1)
	testutil.RequireEqual(t, len(doc.Content), 1)

	para := doc.Content[0]
	testutil.Equal(t, para.Type, "paragraph")
	testutil.RequireEqual(t, len(para.Content), 1)
	testutil.Equal(t, para.Content[0].Type, "text")
	testutil.Equal(t, para.Content[0].Text, "Hello world")
}

func TestToJSON_Headings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		markdown string
		level    int
		text     string
	}{
		{"h1", "# Heading 1", 1, "Heading 1"},
		{"h2", "## Heading 2", 2, "Heading 2"},
		{"h3", "### Heading 3", 3, "Heading 3"},
		{"h4", "#### Heading 4", 4, "Heading 4"},
		{"h5", "##### Heading 5", 5, "Heading 5"},
		{"h6", "###### Heading 6", 6, "Heading 6"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ToJSON([]byte(tt.markdown))
			testutil.RequireNoError(t, err)

			var doc Document
			err = json.Unmarshal([]byte(result), &doc)
			testutil.RequireNoError(t, err)

			testutil.RequireEqual(t, len(doc.Content), 1)
			heading := doc.Content[0]
			testutil.Equal(t, heading.Type, "heading")
			testutil.Equal(t, heading.Attrs["level"], float64(tt.level))
			testutil.RequireEqual(t, len(heading.Content), 1)
			testutil.Equal(t, heading.Content[0].Text, tt.text)
		})
	}
}

func TestToJSON_Formatting(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		markdown string
		mark     string
	}{
		{"bold", "**bold**", "strong"},
		{"italic", "*italic*", "em"},
		{"inline_code", "`code`", "code"},
		{"strikethrough", "~~strike~~", "strike"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := ToJSON([]byte(tt.markdown))
			testutil.RequireNoError(t, err)
			testutil.RequireNoError(t, err)

			var doc Document
			err = json.Unmarshal([]byte(result), &doc)
			testutil.RequireNoError(t, err)

			testutil.RequireEqual(t, len(doc.Content), 1)
			para := doc.Content[0]
			testutil.Equal(t, para.Type, "paragraph")

			var foundMark bool
			for _, node := range para.Content {
				if len(node.Marks) > 0 {
					for _, mark := range node.Marks {
						if mark.Type == tt.mark {
							foundMark = true
							break
						}
					}
				}
			}
			testutil.True(t, foundMark, fmt.Sprintf("expected to find mark %s", tt.mark))
		})
	}
}

func TestToJSON_Links(t *testing.T) {
	t.Parallel()
	input := "[Example](https://example.com)"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]

	var foundLink bool
	for _, node := range para.Content {
		for _, mark := range node.Marks {
			if mark.Type == "link" {
				foundLink = true
				testutil.Equal(t, mark.Attrs["href"], "https://example.com")
				testutil.Equal(t, node.Text, "Example")
			}
		}
	}
	testutil.True(t, foundLink, "expected to find link mark")
}

func TestToJSON_BulletList(t *testing.T) {
	t.Parallel()
	input := "- Item one\n- Item two\n- Item three"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	list := doc.Content[0]
	testutil.Equal(t, list.Type, "bulletList")
	testutil.Len(t, list.Content, 3)

	for i, item := range list.Content {
		testutil.Equal(t, item.Type, "listItem")
		testutil.RequireEqual(t, len(item.Content), 1)
		para := item.Content[0]
		testutil.Equal(t, para.Type, "paragraph")
		expected := []string{"Item one", "Item two", "Item three"}[i]
		testutil.RequireEqual(t, len(para.Content), 1)
		testutil.Equal(t, para.Content[0].Text, expected)
	}
}

func TestToJSON_OrderedList(t *testing.T) {
	t.Parallel()
	input := "1. First\n2. Second\n3. Third"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	list := doc.Content[0]
	testutil.Equal(t, list.Type, "orderedList")
	testutil.Equal(t, list.Attrs["order"], float64(1))
	testutil.Len(t, list.Content, 3)
}

func TestToJSON_CodeBlock(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		markdown string
		language string
		code     string
	}{
		{
			name:     "without_language",
			markdown: "```\ncode here\n```",
			language: "",
			code:     "code here",
		},
		{
			name:     "with_language",
			markdown: "```python\nprint(\"hello\")\n```",
			language: "python",
			code:     "print(\"hello\")",
		},
		{
			name:     "go_multiline",
			markdown: "```go\nfunc main() {\n    fmt.Println(\"hello\")\n}\n```",
			language: "go",
			code:     "func main() {\n    fmt.Println(\"hello\")\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := ToJSON([]byte(tt.markdown))
			testutil.RequireNoError(t, err)

			var doc Document
			err = json.Unmarshal([]byte(result), &doc)
			testutil.RequireNoError(t, err)

			testutil.RequireEqual(t, len(doc.Content), 1)
			block := doc.Content[0]
			testutil.Equal(t, block.Type, "codeBlock")

			if tt.language != "" {
				testutil.Equal(t, block.Attrs["language"], tt.language)
			}

			testutil.RequireEqual(t, len(block.Content), 1)
			testutil.Equal(t, block.Content[0].Text, tt.code)
		})
	}
}

func TestToJSON_Blockquote(t *testing.T) {
	t.Parallel()
	input := "> This is a quote"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	quote := doc.Content[0]
	testutil.Equal(t, quote.Type, "blockquote")
	testutil.RequireEqual(t, len(quote.Content), 1)
	testutil.Equal(t, quote.Content[0].Type, "paragraph")
}

func TestToJSON_HorizontalRule(t *testing.T) {
	t.Parallel()
	input := "Above\n\n---\n\nBelow"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.Len(t, doc.Content, 3)
	testutil.Equal(t, doc.Content[0].Type, "paragraph")
	testutil.Equal(t, doc.Content[1].Type, "rule")
	testutil.Equal(t, doc.Content[2].Type, "paragraph")
}

func TestToJSON_Table(t *testing.T) {
	t.Parallel()
	input := "| Header 1 | Header 2 |\n|----------|----------|\n| Cell 1   | Cell 2   |"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	table := doc.Content[0]
	testutil.Equal(t, table.Type, "table")
	testutil.Len(t, table.Content, 2)

	headerRow := table.Content[0]
	testutil.Equal(t, headerRow.Type, "tableRow")
	testutil.Len(t, headerRow.Content, 2)
	testutil.Equal(t, headerRow.Content[0].Type, "tableHeader")

	dataRow := table.Content[1]
	testutil.Equal(t, dataRow.Type, "tableRow")
	testutil.Len(t, dataRow.Content, 2)
	testutil.Equal(t, dataRow.Content[0].Type, "tableCell")
}

func TestToJSON_EmptyInput(t *testing.T) {
	t.Parallel()
	result, err := ToJSON([]byte(""))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.Equal(t, doc.Type, "doc")
	testutil.Equal(t, doc.Version, 1)
	testutil.Empty(t, doc.Content)
}

func TestToJSON_NestedList(t *testing.T) {
	t.Parallel()
	input := "- Item one\n  - Nested one\n  - Nested two\n- Item two"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	list := doc.Content[0]
	testutil.Equal(t, list.Type, "bulletList")

	firstItem := list.Content[0]
	testutil.Equal(t, firstItem.Type, "listItem")

	var foundNestedList bool
	for _, child := range firstItem.Content {
		if child.Type == "bulletList" {
			foundNestedList = true
			testutil.Len(t, child.Content, 2)
		}
	}
	testutil.True(t, foundNestedList, "expected nested bullet list")
}

func TestToJSON_BoldAndItalicCombined(t *testing.T) {
	t.Parallel()
	input := "***bold and italic***"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]

	var foundStrong, foundEm bool
	for _, node := range para.Content {
		for _, mark := range node.Marks {
			if mark.Type == "strong" {
				foundStrong = true
			}
			if mark.Type == "em" {
				foundEm = true
			}
		}
	}
	testutil.True(t, foundStrong, "expected strong mark")
	testutil.True(t, foundEm, "expected em mark")
}

func TestToJSON_OutputIsValidJSON(t *testing.T) {
	t.Parallel()
	inputs := []string{
		"# Simple heading",
		"Paragraph with **bold** and *italic*",
		"- Item 1\n- Item 2",
		"```go\ncode\n```",
		"| A | B |\n|---|---|\n| 1 | 2 |",
	}

	for _, input := range inputs {
		result, err := ToJSON([]byte(input))
		testutil.RequireNoError(t, err)

		var parsed map[string]interface{}
		err = json.Unmarshal([]byte(result), &parsed)
		testutil.RequireNoError(t, err)

		testutil.Equal(t, parsed["type"], "doc")
		testutil.Equal(t, parsed["version"], float64(1))
	}
}

func TestToJSON_Images_AltText(t *testing.T) {
	t.Parallel()
	input := "![Alt text](https://example.com/image.png)"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]
	testutil.Equal(t, para.Type, "paragraph")
	testutil.RequireEqual(t, len(para.Content), 1)
	testutil.Equal(t, para.Content[0].Text, "Alt text")
}

func TestToJSON_WhitespaceInCodeBlock(t *testing.T) {
	t.Parallel()
	input := "```\n    indented code\n        more indented\n```"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	block := doc.Content[0]
	testutil.Equal(t, block.Type, "codeBlock")
	testutil.RequireEqual(t, len(block.Content), 1)

	text := block.Content[0].Text
	testutil.Contains(t, text, "    indented")
	testutil.Contains(t, text, "        more indented")
}

func TestToJSON_NestedBlockquote(t *testing.T) {
	t.Parallel()
	input := "> Quote with **bold** text\n>\n> And a list:\n> - Item 1\n> - Item 2"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	quote := doc.Content[0]
	testutil.Equal(t, quote.Type, "blockquote")
	testutil.True(t, len(quote.Content) > 0, "blockquote should have content")
}

func TestToJSON_HardLineBreak(t *testing.T) {
	t.Parallel()
	input := "Line one  \nLine two"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]
	testutil.Equal(t, para.Type, "paragraph")

	var foundBreak bool
	for _, node := range para.Content {
		if node.Type == "hardBreak" {
			foundBreak = true
			break
		}
	}
	testutil.True(t, foundBreak, "expected hardBreak node")
}

func TestToDocument_LineBreaks(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, markdown, want string }{
		{"soft break is a space", "line one\nline two", "line one line two"},
		{"soft break inside bold", "**a\nb**", "a b"},
		{"soft break after code span", "`x`\nnext", "x next"},
		{"soft break in list item", "- a\n  b", "a b"},
		{"hard break by spaces", "a  \nb", "a|b"},
		{"hard break by backslash", "a\\\nb", "a|b"},
		{"hard break after code span", "`x`  \nnext", "x|next"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			doc := ToDocument(c.markdown)
			inline := doc.Content[0].Content
			if doc.Content[0].Type == "bulletList" {
				inline = doc.Content[0].Content[0].Content[0].Content
			}
			var got strings.Builder
			for _, n := range inline {
				if n.Type == "hardBreak" {
					got.WriteString("|")
				}
				got.WriteString(n.Text)
			}
			if got.String() != c.want {
				t.Errorf("text = %q, want %q", got.String(), c.want)
			}
			assertNoEmptyTextNodes(t, doc.Content)
		})
	}
}

func TestToJSON_InlineCodePreservesContent(t *testing.T) {
	t.Parallel()
	input := "Use `fmt.Println()` to print"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]

	var foundCode bool
	for _, node := range para.Content {
		for _, mark := range node.Marks {
			if mark.Type == "code" {
				foundCode = true
				testutil.Equal(t, node.Text, "fmt.Println()")
			}
		}
	}
	testutil.True(t, foundCode, "expected code mark")
}

func TestToDocument_Empty(t *testing.T) {
	t.Parallel()
	doc := ToDocument("")
	testutil.Nil(t, doc)
}

func TestToDocument_PlainText(t *testing.T) {
	t.Parallel()
	doc := ToDocument("Hello world")
	testutil.NotNil(t, doc)
	testutil.Equal(t, doc.Type, "doc")
	testutil.Equal(t, doc.Version, 1)
	testutil.RequireEqual(t, len(doc.Content), 1)
	testutil.Equal(t, doc.Content[0].Type, "paragraph")
	testutil.RequireEqual(t, len(doc.Content[0].Content), 1)
	testutil.Equal(t, doc.Content[0].Content[0].Text, "Hello world")
}

func TestToDocument_ToPlainText(t *testing.T) {
	t.Parallel()
	doc := ToDocument("# Title\n\nSome text\n\n- Item 1\n- Item 2")
	testutil.NotNil(t, doc)

	text := doc.ToPlainText()
	testutil.Contains(t, text, "Title")
	testutil.Contains(t, text, "Some text")
	testutil.Contains(t, text, "Item 1")
	testutil.Contains(t, text, "Item 2")
}

func TestToPlainText_Nil(t *testing.T) {
	t.Parallel()
	var doc *Document
	testutil.Equal(t, doc.ToPlainText(), "")
}

func TestToJSON_IndentedCodeBlock(t *testing.T) {
	t.Parallel()
	input := "    code line one\n    code line two"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	block := doc.Content[0]
	testutil.Equal(t, block.Type, "codeBlock")
	testutil.Nil(t, block.Attrs)
	testutil.RequireEqual(t, len(block.Content), 1)
	testutil.Contains(t, block.Content[0].Text, "code line one")
	testutil.Contains(t, block.Content[0].Text, "code line two")
}

func TestToJSON_AutoLink(t *testing.T) {
	t.Parallel()
	input := "Visit <https://example.com> for info"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]

	var foundAutoLink bool
	for _, node := range para.Content {
		for _, mark := range node.Marks {
			if mark.Type == "link" {
				foundAutoLink = true
				testutil.Equal(t, mark.Attrs["href"], "https://example.com")
				testutil.Equal(t, node.Text, "https://example.com")
			}
		}
	}
	testutil.True(t, foundAutoLink, "expected to find auto-linked URL")
}

func TestToJSON_RawHTMLKeptAsText(t *testing.T) {
	t.Parallel()
	input := "Before <span>raw</span> after"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	para := doc.Content[0]

	// ADF cannot render HTML, so the tags stay as the text they were written as.
	var allText string
	for _, node := range para.Content {
		allText += node.Text
	}
	testutil.Equal(t, allText, input)
}

// inlineSpans describes inline nodes as their text, followed by their mark types in
// braces when they have any.
func inlineSpans(nodes []*Node) []string {
	spans := make([]string, 0, len(nodes))
	for _, n := range nodes {
		span := n.Text
		if len(n.Marks) > 0 {
			var types []string
			for _, m := range n.Marks {
				types = append(types, m.Type)
			}
			span += "{" + strings.Join(types, ",") + "}"
		}
		spans = append(spans, span)
	}
	return spans
}

func TestToDocument_KeepsInlineRawHTMLAsText(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, markdown string
		want           []string
	}{
		{"placeholder", "Use <x> as placeholder", []string{"Use ", "<x>", " as placeholder"}},
		{"generic type", "returns List<String> here", []string{"returns List", "<String>", " here"}},
		{"span", "Before <span>raw</span> after", []string{"Before ", "<span>", "raw", "</span>", " after"}},
		{"line break tag", "line<br>next", []string{"line", "<br>", "next"}},
		{"comment", "a <!-- note --> b", []string{"a ", "<!-- note -->", " b"}},
		{"in bold", "**bold <x> text**", []string{"bold {strong}", "<x>{strong}", " text{strong}"}},
		{"tag across lines", "x <a\nhref=\"y\"> z", []string{"x ", `<a href="y">`, " z"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			doc := ToDocument(c.markdown)
			testutil.RequireEqual(t, len(doc.Content), 1)
			got := inlineSpans(doc.Content[0].Content)
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("spans = %q, want %q", got, c.want)
			}
		})
	}
}

func TestToDocument_KeepsHTMLBlockAsParagraph(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, block, want string }{
		{"placeholder", "<ticket-key>", "<ticket-key>"},
		{"comment", "<!-- note -->", "<!-- note -->"},
		{"lines joined like a paragraph", "<div>\nhello\n</div>", "<div> hello </div>"},
		{"closure line", "<!--\nnote\n-->", "<!-- note -->"},
		{"closure line after indented line", "<pre>\n  code\n</pre>", "<pre> code </pre>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			// Paragraphs around the block keep ToDocument from falling back to the raw input.
			doc := ToDocument("before\n\n" + c.block + "\n\nafter")
			testutil.RequireEqual(t, len(doc.Content), 3)
			para := doc.Content[1]
			testutil.Equal(t, para.Type, "paragraph")
			got := inlineSpans(para.Content)
			if strings.Join(got, "|") != c.want {
				t.Errorf("spans = %q, want %q", got, c.want)
			}
		})
	}
}

func TestToDocument_LiteralAngleBracketsUnchanged(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, markdown string
		want           []string
	}{
		{"autolink", "<https://example.com>", []string{"https://example.com{link}"}},
		{"code span", "`<x>`", []string{"<x>{code}"}},
		{"escaped bracket", `\<x>`, []string{"<x>"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := inlineSpans(ToDocument(c.markdown).Content[0].Content)
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("spans = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSplitLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"trailing newline stripped", "a\nb\n", []string{"a", "b"}},
		{"single line", "single", []string{"single"}},
		{"empty string", "", []string{}},
		{"multiple trailing newlines", "a\n\n\n", []string{"a"}},
		{"no trailing newline", "a\nb", []string{"a", "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := splitLines(tt.input)
			testutil.Equal(t, got, tt.want)
		})
	}
}

func TestToPlainText_CodeBlock(t *testing.T) {
	t.Parallel()
	doc := &Document{
		Type:    "doc",
		Version: 1,
		Content: []*Node{
			{
				Type: "codeBlock",
				Content: []*Node{
					{Type: "text", Text: "fmt.Println()"},
				},
			},
		},
	}

	text := doc.ToPlainText()
	testutil.Contains(t, text, "fmt.Println()")
}

func TestToPlainText_Blockquote(t *testing.T) {
	t.Parallel()
	doc := &Document{
		Type:    "doc",
		Version: 1,
		Content: []*Node{
			{
				Type: "blockquote",
				Content: []*Node{
					{
						Type: "paragraph",
						Content: []*Node{
							{Type: "text", Text: "Quoted"},
						},
					},
				},
			},
		},
	}

	text := doc.ToPlainText()
	testutil.Contains(t, text, "> Quoted")
}

func TestToPlainText_Rule(t *testing.T) {
	t.Parallel()
	doc := &Document{
		Type:    "doc",
		Version: 1,
		Content: []*Node{
			{Type: "rule"},
		},
	}

	text := doc.ToPlainText()
	testutil.Contains(t, text, "---")
}

func TestToPlainText_UnknownNodeType(t *testing.T) {
	t.Parallel()
	doc := &Document{
		Type:    "doc",
		Version: 1,
		Content: []*Node{
			{Type: "unknownWidget", Text: "fallback text"},
		},
	}

	text := doc.ToPlainText()
	testutil.Contains(t, text, "fallback text")
}

func TestToPlainText_UnknownNodeWithChildren(t *testing.T) {
	t.Parallel()
	doc := &Document{
		Type:    "doc",
		Version: 1,
		Content: []*Node{
			{
				Type: "panel",
				Content: []*Node{
					{
						Type: "paragraph",
						Content: []*Node{
							{Type: "text", Text: "inner"},
						},
					},
				},
			},
		},
	}

	text := doc.ToPlainText()
	testutil.Contains(t, text, "inner")
}

// TestToDocument_NoSubscriptSuperscript verifies the standard parser does NOT
// convert ~text~ to subscript or ^text^ to superscript.
func TestToDocument_NoSubscriptSuperscript(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
	}{
		{name: "even tildes", input: "signal~webapp~frontend"},
		{name: "subscript pattern", input: "H~2~O"},
		{name: "superscript pattern", input: "x^2^y"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := ToDocument(tt.input)
			testutil.NotNil(t, doc)
			for _, block := range doc.Content {
				for _, node := range block.Content {
					for _, mark := range node.Marks {
						if mark.Type == "subsup" {
							t.Errorf("ToDocument should not produce subsup marks, found on %q", node.Text)
						}
					}
				}
			}
		})
	}
}

// TestToDocumentWiki_ProducesSubSupAndUnderline verifies the wiki parser
// correctly converts ~text~, ^text^, and ++text++ to ADF marks.
func TestToDocumentWiki_ProducesSubSupAndUnderline(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		markType string
		markAttr map[string]any // nil if no attrs expected
	}{
		{name: "subscript", input: "H~2~O", markType: "subsup", markAttr: map[string]any{"type": "sub"}},
		{name: "superscript", input: "x^2^y", markType: "subsup", markAttr: map[string]any{"type": "sup"}},
		{name: "underline", input: "++important++", markType: "underline", markAttr: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := ToDocumentWiki(tt.input)
			testutil.NotNil(t, doc)
			var found bool
			for _, block := range doc.Content {
				for _, node := range block.Content {
					for _, mark := range node.Marks {
						if mark.Type == tt.markType {
							found = true
							if tt.markAttr != nil {
								for k, v := range tt.markAttr {
									testutil.Equal(t, mark.Attrs[k], v)
								}
							}
						}
					}
				}
			}
			testutil.True(t, found, fmt.Sprintf("ToDocumentWiki should produce %s mark", tt.markType))
		})
	}
}

// TestToJSON_NoSubscriptSuperscript verifies ToJSON uses the standard parser
// and does NOT produce subsup marks (same as ToDocument).
func TestToJSON_NoSubscriptSuperscript(t *testing.T) {
	t.Parallel()
	result, err := ToJSON([]byte("signal~webapp~frontend"))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	for _, block := range doc.Content {
		for _, node := range block.Content {
			for _, mark := range node.Marks {
				if mark.Type == "subsup" {
					t.Errorf("ToJSON should not produce subsup marks, found on %q", node.Text)
				}
			}
		}
	}
}

func TestToJSON_NonEmptyCodeBlockKeepsTextChild(t *testing.T) {
	t.Parallel()
	result, err := ToJSON([]byte("```go\nfmt.Println(\"hi\")\n```"))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	testutil.RequireEqual(t, len(doc.Content), 1)
	cb := doc.Content[0]
	testutil.Equal(t, cb.Type, "codeBlock")
	testutil.RequireEqual(t, len(cb.Content), 1)
	testutil.Equal(t, cb.Content[0].Type, "text")
	testutil.Equal(t, cb.Content[0].Text, "fmt.Println(\"hi\")")
}

func TestToJSON_EmptyCodeBlock(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
	}{
		{"fenced empty no lang", "```\n```"},
		{"fenced empty with lang", "```bash\n```"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			result, err := ToJSON([]byte(tc.input))
			testutil.RequireNoError(t, err)

			var doc Document
			err = json.Unmarshal([]byte(result), &doc)
			testutil.RequireNoError(t, err)

			assertNoEmptyTextNodes(t, doc.Content)
		})
	}
}

func TestToJSON_EmptyTableCell(t *testing.T) {
	t.Parallel()
	input := "| a | |\n|---|---|\n| | b |\n"
	result, err := ToJSON([]byte(input))
	testutil.RequireNoError(t, err)

	var doc Document
	err = json.Unmarshal([]byte(result), &doc)
	testutil.RequireNoError(t, err)

	assertNoEmptyTextNodes(t, doc.Content)
}

func TestToJSON_NoEmptyTextNodes(t *testing.T) {
	t.Parallel()
	inputs := []string{
		"```\n```",
		"```go\n```",
		"| a | |\n|---|---|\n| | b |\n",
		"Plain paragraph with **bold**.",
		"# Heading\n\nText\n\n```\n```\n\n| x | |\n|---|---|\n| | y |\n",
	}
	for _, input := range inputs {
		input := input
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			result, err := ToJSON([]byte(input))
			testutil.RequireNoError(t, err)

			var doc Document
			err = json.Unmarshal([]byte(result), &doc)
			testutil.RequireNoError(t, err)

			assertNoEmptyTextNodes(t, doc.Content)
		})
	}
}

func TestToDocument_EmptyCodeBlock_NoEmptyTextNodes(t *testing.T) {
	t.Parallel()
	doc := ToDocument("Before\n\n```\n```\n\nAfter")
	if doc == nil {
		t.Fatal("ToDocument returned nil")
	}
	assertNoEmptyTextNodes(t, doc.Content)
}

func assertNoEmptyTextNodes(t *testing.T, nodes []*Node) {
	t.Helper()
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if n.Type == "text" && n.Text == "" {
			t.Errorf("found empty text node: %+v", n)
		}
		if len(n.Content) > 0 {
			assertNoEmptyTextNodes(t, n.Content)
		}
	}
}

func TestToPlainText_NodesWithTextInAttrs(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/attr_text_nodes.json")
	testutil.RequireNoError(t, err)

	var doc Document
	testutil.RequireNoError(t, json.Unmarshal(data, &doc))

	want := "See https://example.atlassian.net/browse/PROJ-1 for details.\n" +
		"Ping @Jane Doe\n" +
		"https://example.com/block\n" +
		"https://example.com/embed\n"
	testutil.Equal(t, doc.ToPlainText(), want)
}

func TestToDocument_DecodesMarkdownEscapesInText(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, markdown, want string }{
		{"escaped underscore", `:rotating\_light: x`, ":rotating_light: x"},
		{"escaped star and bracket", `\*star* \[b]`, "*star* [b]"},
		{"escaped backslash", `back\\slash`, `back\slash`},
		{"backslash before a letter stays", `back\slash`, `back\slash`},
		{"named entity", `A &gt; B &amp; C`, "A > B & C"},
		{"numeric entities", `&#62; &#x3E;`, "> >"},
		{"unknown entity stays", `&nosuchentity; & alone`, "&nosuchentity; & alone"},
		{"escaped entity stays literal", `\&gt;`, "&gt;"},
		{"bare ampersand before an escape and an entity", `R&D a\_b &gt; c`, "R&D a_b > c"},
		{"bare ampersand before an escaped entity", `a & \&gt;`, "a & &gt;"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			doc := ToDocument(c.markdown)
			var got strings.Builder
			for _, n := range doc.Content[0].Content {
				got.WriteString(n.Text)
			}
			if got.String() != c.want {
				t.Errorf("text = %q, want %q", got.String(), c.want)
			}
		})
	}
}

func TestToDocument_KeepsEscapesInCode(t *testing.T) {
	t.Parallel()
	doc := ToDocument("`a\\_b &gt;`")
	if got := doc.Content[0].Content[0].Text; got != `a\_b &gt;` {
		t.Errorf("code span text = %q", got)
	}
	doc = ToDocument("```\na\\_b &gt;\n```")
	if got := doc.Content[0].Content[0].Text; got != "a\\_b &gt;" {
		t.Errorf("code block text = %q", got)
	}
}

func TestToDocument_DecodesImageAltText(t *testing.T) {
	t.Parallel()
	doc := ToDocument(`![a\_b &gt;](https://example.com/i.png)`)
	if got := doc.Content[0].Content[0].Text; got != "a_b >" {
		t.Errorf("alt text = %q", got)
	}
}

func TestToDocument_CodeMarkKeepsOnlyLink(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, markdown string
		parse          func(string) *Document
		want           []string
	}{
		{"code in bold", "**a `b`**", ToDocument, []string{"code"}},
		{"code in italic", "*a `b`*", ToDocument, []string{"code"}},
		{"code in strikethrough", "~~a `b`~~", ToDocument, []string{"code"}},
		{"code in link", "[a `b`](https://example.com)", ToDocument, []string{"link", "code"}},
		{"code in link in bold", "**[a `b`](https://example.com)**", ToDocument, []string{"link", "code"}},
		{"code in underline (wiki)", "++a `b`++", ToDocumentWiki, []string{"code"}},
		{"code in superscript (wiki)", "^a `b`^", ToDocumentWiki, []string{"code"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var code *Node
			for _, n := range c.parse(c.markdown).Content[0].Content {
				if n.Text == "b" {
					code = n
				}
			}
			if code == nil {
				t.Fatalf("no text node for the code span in %q", c.markdown)
			}
			var got []string
			for _, m := range code.Marks {
				got = append(got, m.Type)
			}
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("code span marks = %v, want %v", got, c.want)
			}
		})
	}
}
