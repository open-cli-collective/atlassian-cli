package adf

import (
	"fmt"
	"strings"
)

// BlockRenderer renders a block node in a tool's own syntax. It returns the
// node's Markdown and true, or false to leave the node to MarkdownRenderer.
// renderBlocks renders child block nodes as Markdown.
type BlockRenderer func(node *Node, renderBlocks func([]*Node) string) (string, bool)

// MarkdownRenderer renders an ADF document as Markdown, the reverse of
// ToDocument. Block, when set, is offered every block node first.
type MarkdownRenderer struct {
	Block BlockRenderer
}

// ToMarkdown renders the document as Markdown.
func (d *Document) ToMarkdown() string {
	return MarkdownRenderer{}.Render(d)
}

// Render renders doc as Markdown that ends in a single newline, or "" for a
// document with no content.
func (r MarkdownRenderer) Render(doc *Document) string {
	if doc == nil {
		return ""
	}
	var sb strings.Builder
	r.renderBlockNodes(&sb, doc.Content, 0, false)

	result := strings.TrimRight(sb.String(), "\n")
	if result != "" {
		result += "\n"
	}
	return result
}

// renderBlockNodes renders a slice of block-level ADF nodes as markdown.
func (r MarkdownRenderer) renderBlockNodes(sb *strings.Builder, nodes []*Node, depth int, inList bool) {
	for i, node := range nodes {
		r.renderBlockNode(sb, node, depth, inList)

		// Add blank line between top-level block nodes (not inside lists).
		if !inList && i < len(nodes)-1 {
			sb.WriteString("\n")
		}
	}
}

// renderBlockNode renders a single block-level ADF node as markdown.
func (r MarkdownRenderer) renderBlockNode(sb *strings.Builder, node *Node, depth int, inList bool) {
	if r.Block != nil {
		renderBlocks := func(nodes []*Node) string {
			var inner strings.Builder
			r.renderBlockNodes(&inner, nodes, depth, false)
			return inner.String()
		}
		if md, ok := r.Block(node, renderBlocks); ok {
			sb.WriteString(md)
			return
		}
	}

	switch node.Type {
	case "heading":
		renderHeading(sb, node)
	case "paragraph":
		renderParagraph(sb, node)
	case "bulletList":
		r.renderBulletList(sb, node, depth)
	case "orderedList":
		r.renderOrderedList(sb, node, depth)
	case "codeBlock":
		renderCodeBlock(sb, node)
	case "blockquote":
		r.renderBlockquote(sb, node, depth)
	case "table":
		renderTable(sb, node)
	case "rule":
		sb.WriteString("---\n")
	case "mediaSingle", "mediaGroup":
		// Media nodes can't be represented in markdown; skip silently.
	default:
		// Unknown block node: render children as best effort.
		if len(node.Content) > 0 {
			r.renderBlockNodes(sb, node.Content, depth, inList)
		} else if node.Text != "" {
			sb.WriteString(node.Text)
			sb.WriteString("\n")
		}
	}
}

func renderHeading(sb *strings.Builder, node *Node) {
	level := 1
	if l, ok := node.Attrs["level"]; ok {
		switch v := l.(type) {
		case float64:
			level = int(v)
		case int:
			level = v
		}
	}
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}

	sb.WriteString(strings.Repeat("#", level))
	sb.WriteString(" ")
	renderInlineNodes(sb, node.Content)
	sb.WriteString("\n")
}

func renderParagraph(sb *strings.Builder, node *Node) {
	renderInlineNodes(sb, node.Content)
	sb.WriteString("\n")
}

func (r MarkdownRenderer) renderBulletList(sb *strings.Builder, node *Node, depth int) {
	for _, item := range node.Content {
		if item.Type == "listItem" {
			r.renderListItem(sb, item, depth, "- ")
		}
	}
}

func (r MarkdownRenderer) renderOrderedList(sb *strings.Builder, node *Node, depth int) {
	start := 1
	if s, ok := node.Attrs["order"]; ok {
		switch v := s.(type) {
		case float64:
			start = int(v)
		case int:
			start = v
		}
	}

	for i, item := range node.Content {
		if item.Type == "listItem" {
			prefix := fmt.Sprintf("%d. ", start+i)
			r.renderListItem(sb, item, depth, prefix)
		}
	}
}

func (r MarkdownRenderer) renderListItem(sb *strings.Builder, node *Node, depth int, prefix string) {
	indent := strings.Repeat("  ", depth)

	for i, child := range node.Content {
		switch child.Type {
		case "paragraph":
			if i == 0 {
				sb.WriteString(indent)
				sb.WriteString(prefix)
			} else {
				// Continuation paragraphs inside a list item get indent only.
				sb.WriteString(indent)
				sb.WriteString(strings.Repeat(" ", len(prefix)))
			}
			renderInlineNodes(sb, child.Content)
			sb.WriteString("\n")
		case "bulletList":
			r.renderBulletList(sb, child, depth+1)
		case "orderedList":
			r.renderOrderedList(sb, child, depth+1)
		case "codeBlock":
			renderCodeBlock(sb, child)
		default:
			// First child gets the bullet prefix; others are indented.
			if i == 0 {
				sb.WriteString(indent)
				sb.WriteString(prefix)
			}
			r.renderBlockNode(sb, child, depth, true)
		}
	}
}

func renderCodeBlock(sb *strings.Builder, node *Node) {
	lang := ""
	if l, ok := node.Attrs["language"]; ok {
		if s, ok := l.(string); ok {
			lang = s
		}
	}

	sb.WriteString("```")
	sb.WriteString(lang)
	sb.WriteString("\n")

	for _, child := range node.Content {
		if child.Type == "text" {
			sb.WriteString(child.Text)
		}
	}
	sb.WriteString("\n```\n")
}

func (r MarkdownRenderer) renderBlockquote(sb *strings.Builder, node *Node, depth int) {
	// Render children into a temporary buffer, then prefix each line with "> ".
	var inner strings.Builder
	r.renderBlockNodes(&inner, node.Content, depth, false)

	for _, line := range strings.Split(strings.TrimRight(inner.String(), "\n"), "\n") {
		sb.WriteString("> ")
		sb.WriteString(line)
		sb.WriteString("\n")
	}
}

func renderTable(sb *strings.Builder, node *Node) {
	if len(node.Content) == 0 {
		return
	}

	// Collect all rows.
	var rows [][]string
	for _, row := range node.Content {
		if row.Type != "tableRow" {
			continue
		}
		var cells []string
		for _, cell := range row.Content {
			if cell.Type != "tableCell" && cell.Type != "tableHeader" {
				continue
			}
			var cellBuf strings.Builder
			for _, child := range cell.Content {
				if child.Type == "paragraph" {
					renderInlineNodes(&cellBuf, child.Content)
				}
			}
			cells = append(cells, strings.TrimSpace(cellBuf.String()))
		}
		rows = append(rows, cells)
	}

	if len(rows) == 0 {
		return
	}

	// Determine column count from the widest row.
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	// Pad short rows.
	for i := range rows {
		for len(rows[i]) < maxCols {
			rows[i] = append(rows[i], "")
		}
	}

	// Determine column widths.
	widths := make([]int, maxCols)
	for _, row := range rows {
		for j, cell := range row {
			if len(cell) > widths[j] {
				widths[j] = len(cell)
			}
		}
	}
	// Ensure minimum width of 3 for the separator.
	for i := range widths {
		if widths[i] < 3 {
			widths[i] = 3
		}
	}

	// Render header row.
	sb.WriteString("|")
	for j, cell := range rows[0] {
		sb.WriteString(" ")
		sb.WriteString(cell)
		sb.WriteString(strings.Repeat(" ", widths[j]-len(cell)))
		sb.WriteString(" |")
	}
	sb.WriteString("\n")

	// Render separator.
	sb.WriteString("|")
	for _, w := range widths {
		sb.WriteString(strings.Repeat("-", w+2))
		sb.WriteString("|")
	}
	sb.WriteString("\n")

	// Render data rows.
	for _, row := range rows[1:] {
		sb.WriteString("|")
		for j, cell := range row {
			sb.WriteString(" ")
			sb.WriteString(cell)
			sb.WriteString(strings.Repeat(" ", widths[j]-len(cell)))
			sb.WriteString(" |")
		}
		sb.WriteString("\n")
	}
}

// renderInlineNodes renders a slice of inline ADF nodes (text, marks) as markdown.
func renderInlineNodes(sb *strings.Builder, nodes []*Node) {
	for _, node := range nodes {
		renderInlineNode(sb, node)
	}
}

func renderInlineNode(sb *strings.Builder, node *Node) {
	switch node.Type {
	case "text":
		renderTextWithMarks(sb, node)
	case "hardBreak":
		sb.WriteString("  \n")
	case "inlineCard":
		if url, ok := node.Attrs["url"]; ok {
			if s, ok := url.(string); ok {
				sb.WriteString(s)
			}
		}
	default:
		// Unknown inline node: output text if present.
		if node.Text != "" {
			sb.WriteString(node.Text)
		}
	}
}

// renderTextWithMarks wraps text in appropriate markdown formatting
// based on the marks applied to the text node.
func renderTextWithMarks(sb *strings.Builder, node *Node) {
	text := node.Text
	if text == "" {
		return
	}

	// Check for link mark — needs special handling.
	var linkMark *Mark
	hasCode := false
	hasStrong := false
	hasEm := false
	hasStrike := false

	for _, mark := range node.Marks {
		switch mark.Type {
		case "link":
			linkMark = mark
		case "code":
			hasCode = true
		case "strong":
			hasStrong = true
		case "em":
			hasEm = true
		case "strike":
			hasStrike = true
		}
	}

	// Code mark takes precedence — no nesting inside backticks.
	if hasCode {
		sb.WriteString("`")
		sb.WriteString(text)
		sb.WriteString("`")
		return
	}

	// Build the formatted text with marks.
	if hasStrike {
		text = "~~" + text + "~~"
	}
	if hasEm {
		text = "*" + text + "*"
	}
	if hasStrong {
		text = "**" + text + "**"
	}

	if linkMark != nil {
		href := ""
		if h, ok := linkMark.Attrs["href"]; ok {
			if s, ok := h.(string); ok {
				href = s
			}
		}
		if href != "" {
			sb.WriteString("[")
			sb.WriteString(text)
			sb.WriteString("](")
			sb.WriteString(href)
			sb.WriteString(")")
			return
		}
	}

	sb.WriteString(text)
}
