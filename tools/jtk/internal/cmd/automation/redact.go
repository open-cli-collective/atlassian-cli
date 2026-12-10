package automation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/open-cli-collective/cli-common/secretout"
)

// Component schemas are undocumented, and which secrets Jira returns in plain
// text is unverified, so a secret is recognized by what it is called and by what
// its text looks like.
const secretName = `(?:token|secret|passw|passphrase|pwd|credential|authorization|bearer|cookie|jwt|` +
	`(?:api|access|private|signing|shared|auth|integration|routing)[-_ ]?key)`

var (
	secretNamePattern = regexp.MustCompile(`(?i)` + secretName)

	// The groups are scheme, userinfo, host, path, and query with any fragment. A
	// smart value can hold characters that would otherwise end the URL.
	urlPattern = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)([^\s"'<>/?#]*@)?([^\s"'<>/?#]*)` +
		`((?:\{\{[^}]*\}\}|[^\s"'<>?])*)(\?(?:\{\{[^}]*\}\}|[^\s"'<>])*)?`)

	// A host and path that authorize by themselves: a webhook, a bot API, or a
	// path with a segment that announces a key.
	secretPathPattern = regexp.MustCompile(`(?i)hook[^/]*/[^/]|/bot\d+:|/(?:key|token|secret|api[-_]?key)s?/[^/]`)

	// Named values in a request body: a JSON member, a form field and an XML
	// element. The groups are what comes before the value, the value, and what
	// comes after.
	namedValuePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)("[^"\s]*` + secretName + `[^"\s]*"\s*:\s*")((?:[^"\\]|\\.)+)(")`),
		regexp.MustCompile(`(?i)((?:^|[?&\s])[\w.-]*` + secretName + `[\w.-]*=)([^&\s]+)()`),
		regexp.MustCompile(`(?i)(<[\w:.-]*` + secretName + `[\w:.-]*(?:\s[^<>]*)?>)([^<]+)(</)`),
	}

	// A lone smart value such as {{webResponse.body.access_token}} is a reference.
	referencePattern = regexp.MustCompile(`^\s*\{\{[\w.\[\]-]+\}\}\s*$`)
)

// redactRule replaces what looks like a secret in a rule's JSON, leaving every
// other byte as it is, and returns how many values it replaced.
func redactRule(rule []byte) ([]byte, int, error) {
	var r redactor
	out, err := r.value(rule, scope{})
	if err != nil {
		return nil, 0, fmt.Errorf("looking for secrets in the rule: %w", err)
	}
	return out, r.count, nil
}

// scope is where in a rule a value is.
type scope struct {
	key     string // the object key it is under
	secret  bool   // under a key that holds secrets
	webhook bool   // under a key that holds webhook URLs
}

func (s scope) child(key string) scope {
	lower := strings.ToLower(key)
	return scope{
		key:     key,
		secret:  s.secret || secretNamePattern.MatchString(key) || strings.HasSuffix(lower, "headers"),
		webhook: s.webhook || strings.Contains(lower, "webhook"),
	}
}

// hides reports whether the value itself is the secret, rather than what
// describes one.
func (s scope) hides() bool {
	return s.secret && !slices.Contains([]string{"id", "name", "type"}, s.key)
}

type redactor struct {
	count int
}

// value redacts one JSON value, which starts at raw[0].
func (r *redactor) value(raw []byte, at scope) ([]byte, error) {
	switch raw[0] {
	case '{', '[':
		return r.container(raw, at)
	case '"':
		return r.text(raw, at)
	case 't', 'f', 'n':
		return raw, nil
	}
	if at.hides() {
		r.count++
		return quote(secretout.Redacted)
	}
	return raw, nil
}

func (r *redactor) container(raw []byte, at scope) ([]byte, error) {
	isObject := raw[0] == '{'
	named := isObject && namesSecret(raw)

	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var out []byte
	copied := 0
	for dec.More() {
		childAt := at
		if isObject {
			token, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, _ := token.(string)
			childAt = at.child(key)
			if named && (key == "value" || key == "query") {
				childAt.secret = true
			}
		}
		var child json.RawMessage
		if err := dec.Decode(&child); err != nil {
			return nil, err
		}
		end := int(dec.InputOffset())
		redacted, err := r.value(child, childAt)
		if err != nil {
			return nil, err
		}
		out = append(out, raw[copied:end-len(child)]...)
		out = append(out, redacted...)
		copied = end
	}
	return append(out, raw[copied:]...), nil
}

// namesSecret reports whether an object calls its own value a secret, as
// {"name": "Authorization", "value": "..."} does.
func namesSecret(object []byte) bool {
	var labels struct{ Name, Key any }
	_ = json.Unmarshal(object, &labels)
	for _, label := range []any{labels.Name, labels.Key} {
		if nested, ok := label.(map[string]any); ok {
			label = nested["value"]
		}
		if s, ok := label.(string); ok && secretNamePattern.MatchString(s) {
			return true
		}
	}
	return false
}

func (r *redactor) text(raw []byte, at scope) ([]byte, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	if s == "" || referencePattern.MatchString(s) {
		return raw, nil
	}
	before := r.count
	body := strings.TrimLeft(s, " \t\r\n")
	switch {
	case at.hides():
		s = secretout.Redacted
		r.count++
	case strings.IndexAny(body, "{[") == 0 && json.Valid([]byte(body)):
		inner, err := r.value([]byte(body), at)
		if err != nil {
			return nil, err
		}
		s = string(inner)
	default:
		s = urlPattern.ReplaceAllStringFunc(s, func(u string) string { return r.url(u, at) })
		for _, pattern := range namedValuePatterns {
			s = pattern.ReplaceAllStringFunc(s, func(match string) string { return r.namedValue(pattern, match) })
		}
	}
	if r.count == before {
		return raw, nil
	}
	return quote(s)
}

func (r *redactor) url(raw string, at scope) string {
	m := urlPattern.FindStringSubmatch(raw)
	scheme, userinfo, host, path, query := m[1], m[2], m[3], m[4], m[5]
	if userinfo != "" {
		userinfo = secretout.Redacted + "@"
	}
	switch {
	case len(path) > 1 && (at.webhook || secretPathPattern.MatchString(host+path)):
		path, query = "/"+secretout.Redacted, ""
	case len(query) > 1:
		query = "?" + secretout.Redacted
	}
	redacted := scheme + userinfo + host + path + query
	if redacted != raw {
		r.count++
	}
	return redacted
}

func (r *redactor) namedValue(pattern *regexp.Regexp, match string) string {
	m := pattern.FindStringSubmatch(match)
	if referencePattern.MatchString(m[2]) {
		return match
	}
	r.count++
	return m[1] + secretout.Redacted + m[3]
}

// quote is json.Marshal without its escaping of the placeholder's < and >.
func quote(s string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}

// refuseRedacted keeps a redacted export from replacing a live rule's secrets.
func refuseRedacted(filePath string, rule []byte) error {
	// ContainsRedacted knows Go's escaping of the placeholder but not every
	// editor's, so it gets the rule as Go encodes it.
	var decoded any
	if err := json.Unmarshal(rule, &decoded); err != nil {
		return fmt.Errorf("parsing rule JSON: %w", err)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		return fmt.Errorf("re-encoding rule JSON: %w", err)
	}
	if secretout.ContainsRedacted(encoded) {
		return fmt.Errorf("file %s has %s in place of a secret, which would replace the real value; "+
			"get the rule with 'jtk automation export <rule-id> --to-file <path>' and edit that", filePath, secretout.Redacted)
	}
	return nil
}
