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

	// A URL with more path after a "hook" segment or host is taken for one that
	// authorizes by itself.
	hookPattern = regexp.MustCompile(`(?i)hook[^/]*/[^/]`)

	// Named values inside a request body: a JSON member and a form field. The
	// groups are what comes before the value, the value, and what comes after.
	namedValuePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)("[^"\s]*` + secretName + `[^"\s]*"\s*:\s*")((?:[^"\\]|\\.)+)(")`),
		regexp.MustCompile(`(?i)((?:^|[?&\s])[\w.-]*` + secretName + `[\w.-]*=)([^&\s"'<]+)()`),
	}

	// A lone smart value such as {{webResponse.body.access_token}} is a reference.
	referencePattern = regexp.MustCompile(`^\s*\{\{[\w.\[\]-]+\}\}\s*$`)
)

// redactRule replaces what looks like a secret in a rule's JSON, leaving every
// other byte as it is, and returns how many values it replaced.
func redactRule(rule []byte) ([]byte, int, error) {
	var r redactor
	out, err := r.value(rule, "", false)
	if err != nil {
		return nil, 0, fmt.Errorf("looking for secrets in the rule: %w", err)
	}
	return out, r.count, nil
}

type redactor struct {
	count int
}

// value redacts one JSON value, which starts at raw[0]. key is the object key it
// is under, and secret says that everything under that key is one.
func (r *redactor) value(raw []byte, key string, secret bool) ([]byte, error) {
	switch raw[0] {
	case '{', '[':
		return r.container(raw, key, secret)
	case '"':
		return r.text(raw, key, secret)
	}
	return raw, nil
}

func (r *redactor) container(raw []byte, key string, secret bool) ([]byte, error) {
	isObject := raw[0] == '{'
	labeledSecret := isObject && secretNamePattern.MatchString(label(raw))

	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var out []byte
	copied := 0
	for dec.More() {
		childKey, childSecret := key, secret
		if isObject {
			token, err := dec.Token()
			if err != nil {
				return nil, err
			}
			childKey, _ = token.(string)
			childSecret = secret || secretNamePattern.MatchString(childKey) || strings.HasSuffix(strings.ToLower(childKey), "headers") ||
				labeledSecret && (childKey == "value" || childKey == "query")
		}
		var child json.RawMessage
		if err := dec.Decode(&child); err != nil {
			return nil, err
		}
		end := int(dec.InputOffset())
		redacted, err := r.value(child, childKey, childSecret)
		if err != nil {
			return nil, err
		}
		out = append(out, raw[copied:end-len(child)]...)
		out = append(out, redacted...)
		copied = end
	}
	return append(out, raw[copied:]...), nil
}

// label is what an object calls its own value, as in {"name": "Authorization",
// "value": "..."}.
func label(object []byte) string {
	var labeled struct{ Name, Key any }
	_ = json.Unmarshal(object, &labeled)
	for _, l := range []any{labeled.Name, labeled.Key} {
		if nested, ok := l.(map[string]any); ok {
			l = nested["value"]
		}
		if s, ok := l.(string); ok {
			return s
		}
	}
	return ""
}

func (r *redactor) text(raw []byte, key string, secret bool) ([]byte, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	if s == "" || referencePattern.MatchString(s) {
		return raw, nil
	}
	before := r.count
	if secret && !slices.Contains([]string{"id", "name", "type"}, key) {
		s = secretout.Redacted
		r.count++
	} else {
		s = urlPattern.ReplaceAllStringFunc(s, func(u string) string { return r.url(u, key) })
		for _, pattern := range namedValuePatterns {
			s = pattern.ReplaceAllStringFunc(s, func(match string) string { return r.namedValue(pattern, match) })
		}
	}
	if r.count == before {
		return raw, nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}

func (r *redactor) url(raw, key string) string {
	m := urlPattern.FindStringSubmatch(raw)
	scheme, userinfo, host, path, query := m[1], m[2], m[3], m[4], m[5]
	if userinfo != "" {
		userinfo = secretout.Redacted + "@"
	}
	isHook := strings.Contains(strings.ToLower(key), "webhook") || hookPattern.MatchString(host+path)
	switch {
	case isHook && len(path) > 1:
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
