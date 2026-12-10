package automation

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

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
