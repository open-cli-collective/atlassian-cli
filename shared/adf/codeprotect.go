package adf

import (
	"strconv"
	"strings"
)

const (
	codePlaceholderPrefix = "MDCODE"
	codePlaceholderSuffix = "END"
)

// CodeRegions holds code set aside from a markdown text so that a rewrite of
// the text (wiki-markup conversion, link or macro preprocessing) cannot change
// it. Placeholders are numbered across every Protect and Hold call on one
// CodeRegions, so a text can be protected again after a rewrite produces more
// code, and one Restore puts all of it back. The zero value is ready to use.
type CodeRegions struct {
	code []string
}

// Protect replaces each fenced code block and inline code span in markdown
// with an alphanumeric placeholder and returns the result. Line breaks around
// a block stay in the text, so line-anchored patterns run over the result see
// the same lines as in markdown.
//
// A fenced block starts at a line whose first characters, after any blanks
// and blockquote markers, are ``` or ~~~, and runs through the closing fence
// line, or to the end of the text when there is none. Skipping blanks and
// markers lets a fence inside a list item or a blockquote count. An inline
// span runs from a backtick run to the next run of the same length on the same
// line; an unmatched run is left as text.
func (r *CodeRegions) Protect(markdown []byte) []byte {
	s := string(markdown)
	var out strings.Builder
	out.Grow(len(s))
	i := 0

	for i < len(s) {
		if i == 0 || s[i-1] == '\n' {
			indent := skipLinePrefix(s, i)
			fence, fenceLen := detectFence(s, indent)
			if fenceLen > 0 {
				end := findClosingFence(s, indent+fenceLen, fence)
				out.WriteString(r.Hold(s[i:end]))
				i = end
				continue
			}
		}

		if s[i] == '`' {
			delimLen := 0
			for i+delimLen < len(s) && s[i+delimLen] == '`' {
				delimLen++
			}
			closeIdx := findClosingBackticks(s, i+delimLen, delimLen)
			if closeIdx >= 0 {
				end := closeIdx + delimLen
				out.WriteString(r.Hold(s[i:end]))
				i = end
				continue
			}
			out.WriteString(s[i : i+delimLen])
			i += delimLen
			continue
		}

		out.WriteByte(s[i])
		i++
	}

	return []byte(out.String())
}

// Hold sets code aside and returns the placeholder that stands for it.
func (r *CodeRegions) Hold(code string) string {
	r.code = append(r.code, code)
	return codePlaceholderPrefix + strconv.Itoa(len(r.code)-1) + codePlaceholderSuffix
}

// Restore replaces every placeholder in text with the code it stands for.
// The latest region goes first, so a region whose code holds an earlier
// placeholder (code protected in one pass, then wrapped in code held in a
// later one) comes back whole. Every copy of a placeholder is replaced, so a
// rewrite that duplicated part of the text cannot leave one behind.
func (r *CodeRegions) Restore(text []byte) []byte {
	s := string(text)
	for id := len(r.code) - 1; id >= 0; id-- {
		placeholder := codePlaceholderPrefix + strconv.Itoa(id) + codePlaceholderSuffix
		s = strings.ReplaceAll(s, placeholder, r.code[id])
	}
	return []byte(s)
}

// skipLinePrefix returns the position after the blanks and blockquote
// markers that open the line starting at i.
func skipLinePrefix(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '>') {
		i++
	}
	return i
}

// detectFence checks if position i starts a fenced code block opener.
// Returns the fence string (e.g. "```") and the total length consumed
// (including the optional language tag and newline), or 0 if not a fence.
func detectFence(s string, i int) (string, int) {
	if i >= len(s) {
		return "", 0
	}

	fenceChar := s[i]
	if fenceChar != '`' && fenceChar != '~' {
		return "", 0
	}

	fenceLen := 0
	for i+fenceLen < len(s) && s[i+fenceLen] == fenceChar {
		fenceLen++
	}
	if fenceLen < 3 {
		return "", 0
	}

	fence := s[i : i+fenceLen]

	end := i + fenceLen
	for end < len(s) && s[end] != '\n' {
		end++
	}
	if end < len(s) {
		end++
	}

	return fence, end - i
}

// findClosingFence finds the end of a fenced code block, returning the
// position at the end of the closing fence line, or the end of s when the
// block is never closed. The newline that ends the closing fence line stays
// outside the block, so the line after it still starts a line once the block
// is replaced by a placeholder.
func findClosingFence(s string, start int, fence string) int {
	i := start
	for i < len(s) {
		lineStart := skipLinePrefix(s, i)
		if strings.HasPrefix(s[lineStart:], fence) {
			end := lineStart + len(fence)
			closingValid := true
			for end < len(s) && s[end] != '\n' {
				if s[end] != ' ' && s[end] != '\t' {
					closingValid = false
					break
				}
				end++
			}
			if closingValid {
				return end
			}
		}
		for i < len(s) && s[i] != '\n' {
			i++
		}
		if i < len(s) {
			i++
		}
	}
	return len(s)
}

// findClosingBackticks finds the position where a matching run of backticks
// starts. Returns -1 if no match is found.
func findClosingBackticks(s string, start, delimLen int) int {
	i := start
	for i < len(s) {
		if s[i] == '`' {
			runStart := i
			runLen := 0
			for i < len(s) && s[i] == '`' {
				runLen++
				i++
			}
			if runLen == delimLen {
				return runStart
			}
			continue
		}
		// CommonMark lets a code span cross a line break, but stopping at the
		// newline keeps a stray backtick from swallowing the rest of the text.
		if s[i] == '\n' {
			return -1
		}
		i++
	}
	return -1
}
