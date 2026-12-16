package credstore

import "testing"

func TestSectionsEqual(t *testing.T) {
	t.Parallel()
	a := Section{URL: "https://acme.atlassian.net", Email: "u@e", APIToken: "t"}
	b := Section{URL: "https://acme.atlassian.net/wiki", Email: "u@e", APIToken: "t"}
	if !SectionsEqual(a, b) {
		t.Fatalf("SectionsEqual should ignore /wiki suffix")
	}

	c := Section{URL: "https://acme.atlassian.net", Email: "u@e", APIToken: "DIFFERENT"}
	if SectionsEqual(a, c) {
		t.Fatalf("SectionsEqual should detect different tokens")
	}
}
