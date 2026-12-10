package automation

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/open-cli-collective/cli-common/secretout"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

func TestRedactRule(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, in, want string
	}{
		{"secret key", `{"token":"dummy"}`, `{"token":"<redacted>"}`},
		{"prefixed secret key", `{"slackBotToken":"dummy"}`, `{"slackBotToken":"<redacted>"}`},
		{"spelled-out key names", `{"clientSecret":"dummy","passwd":"dummy","passphrase":"dummy","pwd":"dummy","jwt":"dummy"}`,
			`{"clientSecret":"<redacted>","passwd":"<redacted>","passphrase":"<redacted>","pwd":"<redacted>","jwt":"<redacted>"}`},
		{"kinds of key", `{"apiKey":"dummy","api-key":"dummy","access_key":"dummy","privateKey":"dummy","routing key":"dummy"}`,
			`{"apiKey":"<redacted>","api-key":"<redacted>","access_key":"<redacted>","privateKey":"<redacted>","routing key":"<redacted>"}`},
		{"authorization names", `{"authorization":"dummy","bearer":"dummy","credential":"dummy","cookie":"dummy"}`,
			`{"authorization":"<redacted>","bearer":"<redacted>","credential":"<redacted>","cookie":"<redacted>"}`},
		{"number under a secret key", `{"token": 123456}`, `{"token": "<redacted>"}`},
		{"everything under a secret key", `{"credentials":{"id":"c1","name":"main","type":"basic","parts":["dummy",{"x":"dummy"}]}}`,
			`{"credentials":{"id":"c1","name":"main","type":"basic","parts":["<redacted>",{"x":"<redacted>"}]}}`},
		{"headers list", `{"customHeaders":[{"id":"h1","name":"X-Team","value":"dummy"}]}`,
			`{"customHeaders":[{"id":"h1","name":"X-Team","value":"<redacted>"}]}`},
		{"headers object", `{"headers":{"X-Team":"dummy"}}`, `{"headers":{"X-Team":"<redacted>"}}`},
		{"value named by name", `{"name":"Authorization","value":"dummy"}`, `{"name":"Authorization","value":"<redacted>"}`},
		{"value named by key", `{"name":"n","key":"api key","value":"dummy"}`, `{"name":"n","key":"api key","value":"<redacted>"}`},
		{"variable named as a secret", `{"name":{"value":"apiToken"},"query":{"type":"SMART","value":"dummy"}}`,
			`{"name":{"value":"apiToken"},"query":{"type":"SMART","value":"<redacted>"}}`},
		{"URL query", `"see https://example.com/a?b=dummy#c, then go"`, `"see https://example.com/a?<redacted> then go"`},
		{"URL query with a smart value", `"https://example.com/{{a?b}}?c={{d e}}&f=dummy"`, `"https://example.com/{{a?b}}?<redacted>"`},
		{"URL userinfo", `"postgres://user:dummy@example.com/db"`, `"postgres://<redacted>@example.com/db"`},
		{"webhook host", `"https://hooks.example.com/T0/dummy"`, `"https://hooks.example.com/<redacted>"`},
		{"webhook path", `"https://example.com/webhooks/1/dummy?wait=true"`, `"https://example.com/<redacted>"`},
		{"URL under a webhook key", `{"webhookUrl":{"type":"FREE","value":"https://example.com/a/dummy"}}`,
			`{"webhookUrl":{"type":"FREE","value":"https://example.com/<redacted>"}}`},
		{"bot URL", `"https://api.example.com/bot123:dummy/sendMessage"`, `"https://api.example.com/<redacted>"`},
		{"key in a URL path", `"https://example.com/trigger/e/with/key/dummy"`, `"https://example.com/<redacted>"`},
		{"form body", `"a=b&client_secret=dum<my\"'&c=d"`, `"a=b&client_secret=<redacted>&c=d"`},
		{"XML body", `"<a><ns:Password x=\"y\">dummy</ns:Password></a>"`, `"<a><ns:Password x=\"y\"><redacted></ns:Password></a>"`},
		{"JSON body", `"{\"a\": 1, \"list\": [{\"name\": \"token\", \"value\": \"dummy\"}]}"`,
			`"{\"a\": 1, \"list\": [{\"name\": \"token\", \"value\": \"<redacted>\"}]}"`},
		{"JSON body in a JSON body", `"{\"a\":\"{\\\"pin_token\\\":5}\"}"`, `"{\"a\":\"{\\\"pin_token\\\":\\\"<redacted>\\\"}\"}"`},
		{"JSON body with a bare smart value", `"{\"id\": {{issue.id}}, \"token\": \"dum\\\"my\"}"`,
			`"{\"id\": {{issue.id}}, \"token\": \"<redacted>\"}"`},
		{"unchanged: no value", `{"token":"","secret":false,"password":null}`, ""},
		{"unchanged: a reference", `{"token":"{{webResponse.body.token}}","body":"token={{a.b}}"}`, ""},
		{"unchanged: plain URLs", `["https://example.com/a/b","https://example.com/docs/webhooks/","https://example.com/?","https://example.com/oauth/token"]`, ""},
		{"unchanged: prose", `["Password: ask for it","tokens = 5","me@example.com"]`, ""},
		{"unchanged: other names", `{"name":"Remind about tokens","author":"a","keyword":"b"}`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			want := tt.want
			if want == "" {
				want = tt.in
			}
			got, count, err := redactRule([]byte(tt.in))
			testutil.RequireNoError(t, err)
			testutil.Equal(t, string(got), want)
			testutil.Equal(t, count, strings.Count(want, secretout.Redacted))
		})
	}
}

func TestCreateAndUpdateRefuseARedactedRule(t *testing.T) {
	t.Parallel()
	for name, rule := range map[string]string{
		"as exported":          readTestdata(t, "rule_with_secrets.redacted.json"),
		"escaped by an editor": `{"rule":{"token":"\u003Credacted\u003e"}}`,
		"inside a value":       `{"rule":{"url":"https://example.com/hook?<redacted>"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "rule.json")
			testutil.RequireNoError(t, os.WriteFile(path, []byte(rule), 0o600))
			opts := optionsThatMustNotCallJira(t)

			for _, err := range []error{
				runUpdate(context.Background(), opts, "rule-1", path),
				runCreate(context.Background(), opts, path),
			} {
				testutil.RequireError(t, err)
				testutil.Contains(t, err.Error(), path)
				testutil.Contains(t, err.Error(), "jtk automation export <rule-id> --to-file")
			}
		})
	}
}
