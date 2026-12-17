package present

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/open-cli-collective/jira-ticket-cli/api"
)

// BodyFormat selects how `issues get` and `comments list` print a description
// or comment body.
type BodyFormat string

// Body formats accepted by --body-format.
const (
	// BodyFormatText prints the body as plain text, truncated unless --fulltext.
	BodyFormatText BodyFormat = "text"
	// BodyFormatMarkdown prints the body as Markdown, in full.
	BodyFormatMarkdown BodyFormat = "markdown"
	// BodyFormatADF prints the body's ADF JSON as Jira returned it, on one line.
	BodyFormatADF BodyFormat = "adf"
)

// BodyFormatUsage is the --body-format flag's help line.
const BodyFormatUsage = "Body format: text, markdown, or adf"

// ParseBodyFormat validates a --body-format value.
func ParseBodyFormat(value string) (BodyFormat, error) {
	switch f := BodyFormat(value); f {
	case BodyFormatText, BodyFormatMarkdown, BodyFormatADF:
		return f, nil
	default:
		return "", fmt.Errorf("invalid body format %q: must be text, markdown, or adf", value)
	}
}

// renderBody prints an ADF body in a markdown or adf format, in full. An absent
// body prints as "".
func renderBody(doc *api.ADFDocument, raw json.RawMessage, format BodyFormat) string {
	if format == BodyFormatADF {
		return string(raw)
	}
	return strings.TrimRight(doc.ToMarkdown(), "\n")
}
