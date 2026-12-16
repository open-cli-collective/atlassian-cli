package testutil

import (
	"os"
	"testing"
)

// PipeStdin returns the read end of a pipe holding input, standing in for the
// stdin an agent or CI job gives a command: a pipe, not a terminal. The write
// end stays open until the test ends, as it does under such a caller.
func PipeStdin(t *testing.T, input string) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	t.Cleanup(func() {
		_ = r.Close()
		_ = w.Close()
	})
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("writing to pipe: %v", err)
	}
	return r
}
