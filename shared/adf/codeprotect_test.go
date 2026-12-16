package adf

import (
	"testing"

	"github.com/open-cli-collective/atlassian-go/testutil"
)

func TestCodeRegionsProtect_FencedBlock(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		input          string
		expectedRegion int
		checkOutput    func(t *testing.T, output string, regions []string)
	}{
		{
			name:           "backtick fence",
			input:          "before\n```\n[[My Page]]\n```\nafter",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.Contains(t, output, "before\n")
				testutil.Contains(t, output, "after")
				testutil.NotContains(t, output, "[[My Page]]")
				testutil.Contains(t, regions[0], "[[My Page]]")
				testutil.Contains(t, regions[0], "```")
			},
		},
		{
			name:           "tilde fence",
			input:          "before\n~~~\n[[My Page]]\n~~~\nafter",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.NotContains(t, output, "[[My Page]]")
				testutil.Contains(t, regions[0], "[[My Page]]")
			},
		},
		{
			name:           "fence with language tag",
			input:          "before\n```markdown\nUse [[Page Title]] syntax\n```\nafter",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.NotContains(t, output, "[[Page Title]]")
				testutil.Contains(t, regions[0], "[[Page Title]]")
				testutil.Contains(t, regions[0], "```markdown")
			},
		},
		{
			name:           "no code block",
			input:          "See [[My Page]] for details",
			expectedRegion: 0,
			checkOutput: func(t *testing.T, output string, _ []string) {
				testutil.Equal(t, "See [[My Page]] for details", output)
			},
		},
		{
			name:           "multiple code blocks",
			input:          "```\n[[A]]\n```\ntext\n```\n[[B]]\n```",
			expectedRegion: 2,
			checkOutput: func(t *testing.T, output string, _ []string) {
				testutil.Contains(t, output, "text")
				testutil.NotContains(t, output, "[[A]]")
				testutil.NotContains(t, output, "[[B]]")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var code CodeRegions
			output := code.Protect([]byte(tt.input))
			regions := code.code
			testutil.Equal(t, tt.expectedRegion, len(regions))
			tt.checkOutput(t, string(output), regions)
		})
	}
}

func TestCodeRegionsProtect_InlineCode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		input          string
		expectedRegion int
		checkOutput    func(t *testing.T, output string, regions []string)
	}{
		{
			name:           "single backtick",
			input:          "Use `[[My Page]]` for links",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.NotContains(t, output, "[[My Page]]")
				testutil.Contains(t, output, "Use ")
				testutil.Contains(t, output, " for links")
				testutil.Equal(t, "`[[My Page]]`", regions[0])
			},
		},
		{
			name:           "double backtick",
			input:          "Use ``[[My Page]]`` for links",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.NotContains(t, output, "[[My Page]]")
				testutil.Equal(t, "``[[My Page]]``", regions[0])
			},
		},
		{
			name:           "no inline code",
			input:          "See [[My Page]] here",
			expectedRegion: 0,
			checkOutput: func(t *testing.T, output string, _ []string) {
				testutil.Equal(t, "See [[My Page]] here", output)
			},
		},
		{
			name:           "mixed inline code and wiki link",
			input:          "Use `[[syntax]]` to link to [[Real Page]]",
			expectedRegion: 1,
			checkOutput: func(t *testing.T, output string, regions []string) {
				testutil.Contains(t, output, "[[Real Page]]")
				testutil.NotContains(t, output, "`[[syntax]]`")
				testutil.Equal(t, "`[[syntax]]`", regions[0])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var code CodeRegions
			output := code.Protect([]byte(tt.input))
			regions := code.code
			testutil.Equal(t, tt.expectedRegion, len(regions))
			tt.checkOutput(t, string(output), regions)
		})
	}
}

func TestCodeRegionsProtect_Mixed(t *testing.T) {
	t.Parallel()
	input := "See [[Page A]] here.\n\n```\n[[Page B]] in code\n```\n\nAlso `[[Page C]]` inline.\n\nAnd [[Page D]] at end."

	var code CodeRegions
	output := code.Protect([]byte(input))
	regions := code.code
	outputStr := string(output)

	// Code regions should be protected
	testutil.Equal(t, 2, len(regions))
	testutil.NotContains(t, outputStr, "[[Page B]]")
	testutil.NotContains(t, outputStr, "[[Page C]]")

	// Non-code wiki links should remain
	testutil.Contains(t, outputStr, "[[Page A]]")
	testutil.Contains(t, outputStr, "[[Page D]]")
}

func TestCodeRegionsRestore(t *testing.T) {
	t.Parallel()
	// Simulate a protect → transform → restore cycle
	input := "before\n```\n[[My Page]]\n```\nafter [[Link]]"

	var code CodeRegions
	protected := code.Protect([]byte(input))

	// Simulate wiki-link replacement on the non-code parts
	protectedStr := string(protected)
	testutil.Contains(t, protectedStr, "[[Link]]")

	// Restore
	restored := code.Restore(protected)
	testutil.Equal(t, input, string(restored))
}

func TestCodeRegionsProtect_UnclosedFence(t *testing.T) {
	t.Parallel()
	// Unclosed fence should protect to end of input
	input := "before\n```\n[[My Page]]\nno closing fence"
	var code CodeRegions
	output := code.Protect([]byte(input))
	regions := code.code
	testutil.Equal(t, 1, len(regions))
	testutil.Contains(t, string(output), "before\n")
	testutil.NotContains(t, string(output), "[[My Page]]")
}

func TestCodeRegionsProtect_UnmatchedBacktick(t *testing.T) {
	t.Parallel()
	// Unmatched backtick should not swallow content
	input := "text `unclosed [[My Page]]"
	var code CodeRegions
	output := code.Protect([]byte(input))
	regions := code.code
	testutil.Equal(t, 0, len(regions))
	testutil.Equal(t, input, string(output))
}

func TestCodeRegionsProtect_IndentedFence(t *testing.T) {
	t.Parallel()
	input := "- step:\n  ```yaml\n  run: ${{ toJson(secrets) }}\n  ```\n- next"
	var code CodeRegions
	output := string(code.Protect([]byte(input)))
	testutil.Equal(t, 1, len(code.code))
	testutil.Equal(t, "- step:\n"+codePlaceholderPrefix+"0"+codePlaceholderSuffix+"\n- next", output)
	testutil.Equal(t, input, string(code.Restore([]byte(output))))
}

// A second Protect after a rewrite continues the numbering, and Restore
// brings back code that wraps an earlier placeholder.
func TestCodeRegionsRestore_Nested(t *testing.T) {
	t.Parallel()
	var code CodeRegions
	first := string(code.Protect([]byte("a `x` b")))
	wrapped := "{{" + first + "}}"
	held := code.Hold("`" + wrapped + "`")
	testutil.Equal(t, "MDCODE1END", held)
	testutil.Equal(t, "`{{a `x` b}}`", string(code.Restore([]byte(held))))
}

func TestCodeRegionsProtect_FenceInBlockquote(t *testing.T) {
	t.Parallel()
	input := "> quoted\n> ```\n> a -b- c\n> ```\n> after"
	var code CodeRegions
	output := string(code.Protect([]byte(input)))
	testutil.Equal(t, 1, len(code.code))
	testutil.Equal(t, "> quoted\n"+codePlaceholderPrefix+"0"+codePlaceholderSuffix+"\n> after", output)
	testutil.Equal(t, input, string(code.Restore([]byte(output))))
}

// The line after a fence still starts a line, so a line-anchored pattern run
// over the protected text matches it.
func TestCodeRegionsProtect_LineAfterFenceStartsALine(t *testing.T) {
	t.Parallel()
	input := "```\ncode\n```\nh2. Title"
	var code CodeRegions
	output := string(code.Protect([]byte(input)))
	testutil.Equal(t, codePlaceholderPrefix+"0"+codePlaceholderSuffix+"\nh2. Title", output)
	testutil.Equal(t, input, string(code.Restore([]byte(output))))
}
