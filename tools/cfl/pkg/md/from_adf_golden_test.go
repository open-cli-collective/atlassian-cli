package md

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
			testutil.Equal(t, got, string(want))
		})
	}
}

// TestFromADF_RoundTripThroughToADF reads each document ToDocument made from
// markdown (testdata/from_adf/md-*.json) as markdown and writes it back with
// ToADF: the document comes back, up to how its text is split into nodes.
func TestFromADF_RoundTripThroughToADF(t *testing.T) {
	t.Parallel()

	docs, err := filepath.Glob(filepath.Join("testdata", "from_adf", "md-*.json"))
	testutil.RequireNoError(t, err)
	if len(docs) == 0 {
		t.Fatal("no testdata/from_adf/md-*.json documents")
	}
	for _, path := range docs {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(path) //nolint:gosec // test fixture path
			testutil.RequireNoError(t, err)
			markdown, err := FromADF(string(data))
			testutil.RequireNoError(t, err)
			back, err := ToADF([]byte(markdown))
			testutil.RequireNoError(t, err)
			testutil.Equal(t, joinedTextJSON(t, back), joinedTextJSON(t, string(data)))
		})
	}
}

// joinedTextJSON re-encodes an ADF document with adjacent text nodes of the
// same marks joined, which ADF reads as one run.
func joinedTextJSON(t *testing.T, adfJSON string) string {
	t.Helper()
	var doc ADFDocument
	testutil.RequireNoError(t, json.Unmarshal([]byte(adfJSON), &doc))
	var join func(nodes []*ADFNode) []*ADFNode
	join = func(nodes []*ADFNode) []*ADFNode {
		var out []*ADFNode
		for _, n := range nodes {
			n.Content = join(n.Content)
			if last := len(out) - 1; last >= 0 && n.Type == "text" && out[last].Type == "text" && reflect.DeepEqual(out[last].Marks, n.Marks) {
				out[last].Text += n.Text
				continue
			}
			out = append(out, n)
		}
		return out
	}
	doc.Content = join(doc.Content)
	b, err := json.Marshal(doc)
	testutil.RequireNoError(t, err)
	return string(b)
}
