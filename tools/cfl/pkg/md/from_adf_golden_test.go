package md

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

// TestFromADF_Golden pins the markdown FromADF prints for each ADF document in
// testdata/from_adf and for the "adf" member of each fixture in testdata/adf.
// The documents come from ToDocument and from the Jira and Confluence editors,
// whose ADF ToDocument never produces. Run with -update to regenerate.
func TestFromADF_Golden(t *testing.T) {
	t.Parallel()

	cases := map[string][]byte{}
	docs, err := filepath.Glob(filepath.Join("testdata", "from_adf", "*.json"))
	testutil.RequireNoError(t, err)
	for _, path := range docs {
		data, err := os.ReadFile(path) //nolint:gosec // test fixture path
		testutil.RequireNoError(t, err)
		cases[strings.TrimSuffix(filepath.Base(path), ".json")] = data
	}
	fixtures, err := filepath.Glob(filepath.Join("testdata", "adf", "*.json"))
	testutil.RequireNoError(t, err)
	for _, path := range fixtures {
		data, err := os.ReadFile(path) //nolint:gosec // test fixture path
		testutil.RequireNoError(t, err)
		var fixture struct {
			ADF json.RawMessage `json:"adf"`
		}
		testutil.RequireNoError(t, json.Unmarshal(data, &fixture))
		cases["fixture-"+strings.TrimSuffix(filepath.Base(path), ".json")] = fixture.ADF
	}
	if len(cases) == 0 {
		t.Fatal("no ADF documents in testdata/from_adf or testdata/adf")
	}

	for name, adfJSON := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := FromADF(string(adfJSON))
			testutil.RequireNoError(t, err)

			goldenPath := filepath.Join("testdata", "from_adf", name+".golden.md")
			if *update {
				testutil.RequireNoError(t, os.WriteFile(goldenPath, []byte(got), 0o600))
				return
			}
			want, err := os.ReadFile(goldenPath) //nolint:gosec // test golden file path
			testutil.RequireNoError(t, err)
			testutil.Equal(t, string(want), got)
		})
	}
}
