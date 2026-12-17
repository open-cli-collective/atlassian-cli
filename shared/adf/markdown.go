package adf

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BlockRenderer renders a block node in a tool's own syntax. It returns the
// node's Markdown, without a trailing newline, and true; or false to leave the
// node to MarkdownRenderer. renderBlocks renders child block nodes as Markdown.
type BlockRenderer func(node *Node, renderBlocks func([]*Node) string) (string, bool)

// MarkdownRenderer renders an ADF document as Markdown, the reverse of
// ToDocument: for the nodes and marks ToDocument produces, ToDocument of the
// output gives the document back. Block, when set, is offered every block node
// first.
//
// Content with no Markdown form prints as text: a mention, status or emoji its
// text, a date as YYYY-MM-DD, a smart link (inlineCard, blockCard, embedCard)
// as an autolink. Panels, expands and other containers print their content.
// Media and bodiless extensions print nothing. Underline, color, sub- and
// superscript marks are dropped.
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
	md := r.blocks(doc.Content)
	if md == "" {
		return ""
	}
	return md + "\n"
}

// blocks renders block nodes separated by a blank line. A node that renders
// empty, such as an empty paragraph, leaves no blank line behind.
func (r MarkdownRenderer) blocks(nodes []*Node) string {
	parts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if md := r.block(node); md != "" {
			parts = append(parts, md)
		}
	}
	return strings.Join(parts, "\n\n")
}

func (r MarkdownRenderer) block(node *Node) string {
	if r.Block != nil {
		if md, ok := r.Block(node, r.blocks); ok {
			return md
		}
	}

	switch node.Type {
	case "paragraph":
		return renderInline(node.Content, false)
	case "heading":
		level, _ := intAttr(node, "level")
		level = min(max(level, 1), 6)
		return strings.Repeat("#", level) + " " + renderInline(node.Content, false)
	case "bulletList", "orderedList":
		return r.list(node)
	case "codeBlock":
		return renderCodeBlock(node)
	case "blockquote":
		return prefixLines(r.blocks(node.Content), "> ")
	case "table":
		return r.table(node)
	case "rule":
		return "---"
	case "blockCard", "embedCard":
		if url := stringAttr(node, "url"); url != "" {
			return "<" + url + ">"
		}
		return ""
	case "mediaSingle", "mediaGroup", "extension":
		return ""
	}

	switch {
	case hasInlineContent(node):
		return renderInline(node.Content, false)
	case len(node.Content) > 0:
		return r.blocks(node.Content)
	default:
		return escapeText(node.Text, true)
	}
}

// list renders a bullet or ordered list. A list item's content is indented by
// the width of its marker, so the item's later blocks and nested lists stay in it.
func (r MarkdownRenderer) list(node *Node) string {
	n := 1
	if node.Type == "orderedList" {
		if order, ok := intAttr(node, "order"); ok {
			n = order
		}
	}
	items := make([]string, 0, len(node.Content))
	for _, item := range node.Content {
		if item.Type != "listItem" {
			continue
		}
		marker := "- "
		if node.Type == "orderedList" {
			marker = strconv.Itoa(n) + ". "
			n++
		}
		body := r.listItemBody(item)
		if body == "" {
			items = append(items, strings.TrimSpace(marker))
			continue
		}
		indented := prefixLines(body, strings.Repeat(" ", len(marker)))
		items = append(items, marker+strings.TrimPrefix(indented, strings.Repeat(" ", len(marker))))
	}
	return strings.Join(items, "\n")
}

// listItemBody renders a list item's blocks. A nested list follows the line
// before it; any other block follows a blank line, so a second paragraph is not
// read as a continuation of the first.
func (r MarkdownRenderer) listItemBody(item *Node) string {
	var sb strings.Builder
	for _, child := range item.Content {
		md := r.block(child)
		if md == "" {
			continue
		}
		if sb.Len() > 0 {
			if child.Type == "bulletList" || child.Type == "orderedList" {
				sb.WriteString("\n")
			} else {
				sb.WriteString("\n\n")
			}
		}
		sb.WriteString(md)
	}
	return sb.String()
}

func renderCodeBlock(node *Node) string {
	var code strings.Builder
	for _, child := range node.Content {
		if child.Type == "text" {
			code.WriteString(child.Text)
		}
	}
	fence := strings.Repeat("`", max(3, longestRun(code.String(), '`')+1))
	return fence + stringAttr(node, "language") + "\n" + code.String() + "\n" + fence
}

// table renders a GFM table. GFM has no table without a header row, so the
// first row is the header. A cell holds one line: its blocks are joined by
// spaces and its pipes escaped.
func (r MarkdownRenderer) table(node *Node) string {
	var rows [][]string
	for _, row := range node.Content {
		if row.Type != "tableRow" {
			continue
		}
		var cells []string
		for _, cell := range row.Content {
			if cell.Type == "tableCell" || cell.Type == "tableHeader" {
				cells = append(cells, r.tableCell(cell))
			}
		}
		rows = append(rows, cells)
	}
	if len(rows) == 0 {
		return ""
	}

	cols := 0
	for _, row := range rows {
		cols = max(cols, len(row))
	}
	widths := make([]int, cols)
	for i := range widths {
		widths[i] = 3
	}
	for i := range rows {
		for len(rows[i]) < cols {
			rows[i] = append(rows[i], "")
		}
		for j, cell := range rows[i] {
			widths[j] = max(widths[j], len(cell))
		}
	}

	lines := make([]string, 0, len(rows)+1)
	for i, row := range rows {
		var sb strings.Builder
		sb.WriteString("|")
		for j, cell := range row {
			sb.WriteString(" " + cell + strings.Repeat(" ", widths[j]-len(cell)) + " |")
		}
		lines = append(lines, sb.String())
		if i == 0 {
			var sep strings.Builder
			sep.WriteString("|")
			for _, w := range widths {
				sep.WriteString(strings.Repeat("-", w+2) + "|")
			}
			lines = append(lines, sep.String())
		}
	}
	return strings.Join(lines, "\n")
}

func (r MarkdownRenderer) tableCell(cell *Node) string {
	parts := make([]string, 0, len(cell.Content))
	for _, child := range cell.Content {
		var md string
		if child.Type == "paragraph" {
			md = renderInline(child.Content, true)
		} else {
			md = strings.ReplaceAll(r.block(child), "\n", " ")
		}
		if md = strings.TrimSpace(md); md != "" {
			parts = append(parts, md)
		}
	}
	return strings.ReplaceAll(strings.Join(parts, " "), "|", `\|`)
}

// renderInline renders inline nodes. A mark spanning several nodes is opened
// once and closed once, so **see [PR](url) now** stays one bold run. In a table
// cell a hard break becomes a space.
func renderInline(nodes []*Node, inCell bool) string {
	w := inlineWriter{inCell: inCell, lineStart: true}
	for _, node := range mergeText(nodes) {
		w.node(node)
	}
	w.closeTo(nil)
	w.flushSpace()
	return w.sb.String()
}

// mergeText joins adjacent text nodes with the same marks, so escaping sees
// whole words: ToDocument splits "snake_case" into "snake" and "_case".
func mergeText(nodes []*Node) []*Node {
	out := make([]*Node, 0, len(nodes))
	for _, node := range nodes {
		if last := len(out) - 1; last >= 0 && node.Type == "text" && out[last].Type == "text" && sameMarks(out[last].Marks, node.Marks) {
			merged := *out[last]
			merged.Text += node.Text
			out[last] = &merged
			continue
		}
		out = append(out, node)
	}
	return out
}

func sameMarks(a, b []*Mark) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Type != b[i].Type || !reflect.DeepEqual(a[i].Attrs, b[i].Attrs) {
			return false
		}
	}
	return true
}

type inlineWriter struct {
	sb        strings.Builder
	open      []*Mark // open marks, outermost first
	space     string  // trailing whitespace held back until the next marks are known
	inCell    bool
	lineStart bool
}

func (w *inlineWriter) node(node *Node) {
	switch node.Type {
	case "text":
		w.text(node.Text, node.Marks)
	case "hardBreak":
		if w.inCell {
			w.text(" ", nil)
			return
		}
		w.closeTo(nil)
		w.flushSpace()
		w.sb.WriteString("  \n")
		w.lineStart = true
	case "mention", "status":
		w.text(stringAttr(node, "text"), node.Marks)
	case "emoji":
		w.text(stringAttr(node, "shortName"), node.Marks)
	case "date":
		w.text(formatDate(stringAttr(node, "timestamp")), node.Marks)
	case "inlineCard":
		if url := stringAttr(node, "url"); url != "" {
			w.literal("<"+url+">", node.Marks)
		}
	default:
		w.text(node.Text, node.Marks)
	}
}

// text writes text with its marks. Whitespace at either end of an emphasis run
// moves outside its delimiters, since "**see **now" is not bold in Markdown.
func (w *inlineWriter) text(text string, marks []*Mark) {
	if text == "" {
		return
	}
	marks, code := markdownMarks(marks)
	if code {
		// ADF forbids code next to strong, em and strike, so inline code in a bold
		// run carries none of them. Keeping the run open around it writes
		// **run `make`**, which ToDocument reads back as the same nodes.
		var around []*Mark
		for _, m := range w.open {
			if m.Type != "link" && !containsMark(marks, m) {
				around = append(around, m)
			}
		}
		w.setMarks(append(around, marks...))
		w.sb.WriteString(codeSpan(text))
		w.lineStart = false
		return
	}
	core := strings.TrimLeft(text, " \t")
	if core == "" {
		w.closeTo(marks)
		w.space += text
		return
	}
	w.closeTo(marks)
	w.space += text[:len(text)-len(core)]
	trimmed := strings.TrimRight(core, " \t")
	w.setMarks(marks)
	w.sb.WriteString(escapeText(trimmed, w.lineStart))
	w.lineStart = false
	w.space = core[len(trimmed):]
}

// literal writes Markdown that needs no escaping, such as an autolink.
func (w *inlineWriter) literal(md string, marks []*Mark) {
	marks, _ = markdownMarks(marks)
	w.setMarks(marks)
	w.sb.WriteString(md)
	w.lineStart = false
}

// setMarks closes the open marks the next node does not carry and opens the ones
// it adds. Held-back whitespace goes after the closing delimiters and before the
// opening ones.
func (w *inlineWriter) setMarks(marks []*Mark) {
	w.closeTo(marks)
	w.flushSpace()
	for _, m := range marks {
		if containsMark(w.open, m) {
			continue
		}
		w.sb.WriteString(openDelimiter(m))
		w.open = append(w.open, m)
		w.lineStart = false
	}
}

// closeTo closes the open marks from the first one marks does not carry; the
// marks inside it close too, since delimiters nest.
func (w *inlineWriter) closeTo(marks []*Mark) {
	keep := 0
	for keep < len(w.open) && containsMark(marks, w.open[keep]) {
		keep++
	}
	for i := len(w.open) - 1; i >= keep; i-- {
		w.sb.WriteString(closeDelimiter(w.open[i]))
	}
	w.open = w.open[:keep]
}

func (w *inlineWriter) flushSpace() {
	w.sb.WriteString(w.space)
	w.space = ""
}

// markdownMarks returns the marks Markdown can write, in the order given, and
// whether the code mark is among them. Code is written as a code span inside
// the other marks.
func markdownMarks(marks []*Mark) ([]*Mark, bool) {
	var out []*Mark
	code := false
	for _, m := range marks {
		switch m.Type {
		case "strong", "em", "strike":
			out = append(out, m)
		case "link":
			if markHref(m) != "" {
				out = append(out, m)
			}
		case "code":
			code = true
		}
	}
	return out, code
}

func containsMark(marks []*Mark, m *Mark) bool {
	for _, other := range marks {
		if other.Type == m.Type && (m.Type != "link" || markHref(other) == markHref(m)) {
			return true
		}
	}
	return false
}

func markHref(m *Mark) string {
	href, _ := m.Attrs["href"].(string)
	return href
}

func openDelimiter(m *Mark) string {
	switch m.Type {
	case "strong":
		return "**"
	case "em":
		return "*"
	case "strike":
		return "~~"
	default: // link
		return "["
	}
}

func closeDelimiter(m *Mark) string {
	if m.Type != "link" {
		return openDelimiter(m)
	}
	href := markHref(m)
	if strings.ContainsAny(href, " <>") || strings.Count(href, "(") != strings.Count(href, ")") {
		href = "<" + href + ">"
	}
	return "](" + href + ")"
}

// codeSpan wraps text in enough backticks to hold the backticks inside it.
func codeSpan(text string) string {
	fence := strings.Repeat("`", longestRun(text, '`')+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") ||
		(strings.HasPrefix(text, " ") && strings.HasSuffix(text, " ") && strings.TrimSpace(text) != "") {
		text = " " + text + " "
	}
	return fence + text + fence
}

var (
	autolinkStart  = regexp.MustCompile(`^<([A-Za-z][A-Za-z0-9+.\-]{1,31}:|[^\s<>@]+@[^\s<>]+>)`)
	orderedLineEnd = regexp.MustCompile(`^[0-9]{1,9}[.)]([ \t]|$)`)
)

// escapeText backslash-escapes the characters Markdown would read as syntax in
// text, so ToDocument reads the text back as written. lineStart marks text that
// begins a line, where #, >, list markers and setext underlines are syntax.
func escapeText(text string, lineStart bool) string {
	var sb strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if lineStart && i == 0 {
			if m := orderedLineEnd.FindString(text); m != "" {
				end := strings.IndexAny(text, ".)")
				sb.WriteString(text[:end] + `\` + text[end:end+1])
				i = end
				continue
			}
		}
		if needsEscape(text, i, lineStart && i == 0) {
			sb.WriteByte('\\')
		}
		sb.WriteByte(c)
	}
	return sb.String()
}

func needsEscape(text string, i int, lineStart bool) bool {
	c := text[i]
	next := byte(0)
	if i+1 < len(text) {
		next = text[i+1]
	}
	prev := byte(0)
	if i > 0 {
		prev = text[i-1]
	}
	switch c {
	case '\\':
		return next == 0 || isASCIIPunct(next)
	case '`', '*':
		return true
	case '_':
		return !isAlnum(prev) || !isAlnum(next)
	case '~':
		return prev == '~' || next == '~'
	case ']':
		return next == '(' || next == '[' || next == ':'
	case '<':
		return autolinkStart.MatchString(text[i:])
	case '&':
		return entityEnd([]byte(text[i:])) > 0
	case '#', '>':
		return lineStart
	case '-':
		return lineStart && (next == 0 || next == ' ' || next == '\t' || onlyChar(text, '-'))
	case '+':
		return lineStart && (next == 0 || next == ' ' || next == '\t')
	case '=':
		return lineStart && onlyChar(text, '=')
	}
	return false
}

func onlyChar(text string, c byte) bool {
	return strings.Trim(text, string(c)+" \t") == ""
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isASCIIPunct(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' || c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

func longestRun(s string, c byte) int {
	longest, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// prefixLines puts prefix before every line of md; blank lines get the prefix
// without its trailing spaces.
func prefixLines(md, prefix string) string {
	lines := strings.Split(md, "\n")
	for i, line := range lines {
		if line == "" {
			lines[i] = strings.TrimRight(prefix, " ")
		} else {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

// hasInlineContent reports whether node holds inline nodes directly, as a
// taskItem or decisionItem does, rather than blocks.
func hasInlineContent(node *Node) bool {
	if len(node.Content) == 0 {
		return false
	}
	switch node.Content[0].Type {
	case "text", "hardBreak", "mention", "emoji", "status", "date", "inlineCard":
		return true
	}
	return false
}

// formatDate formats a date node's timestamp, milliseconds since the epoch, as
// YYYY-MM-DD in UTC, the date Jira shows.
func formatDate(timestamp string) string {
	ms, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return timestamp
	}
	return time.UnixMilli(ms).UTC().Format("2006-01-02")
}

func intAttr(node *Node, key string) (int, bool) {
	switch v := node.Attrs[key].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	}
	return 0, false
}

func stringAttr(node *Node, key string) string {
	s, _ := node.Attrs[key].(string)
	return s
}
