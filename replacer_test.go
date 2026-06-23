package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestReplace(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		target      string
		replacement string
		wantOutput  string
		wantFound   bool
	}{
		{
			name:        "Match case (normal string)",
			input:       "line1\nline2\nline3\n",
			target:      "line2",
			replacement: "line2-updated",
			wantOutput:  "line1\nline2-updated\nline3\n",
			wantFound:   true,
		},
		{
			name:        "Match case (with special chars)",
			input:       "line1\nline2\\line2-1\nline3\n",
			target:      "line2\\line2-1",
			replacement: "line2\\line2-1-updated",
			wantOutput:  "line1\nline2\\line2-1-updated\nline3\n",
			wantFound:   true,
		},
		{
			name:        "Match case (with special spaces)",
			input:       "line1\n  line2\nline3\n",
			target:      "  line2",
			replacement: "  line2-updated",
			wantOutput:  "line1\n  line2-updated\nline3\n",
			wantFound:   true,
		},
		{
			name:        "None match case (with special spaces)",
			input:       "line1\nline2\nline3\n",
			target:      "line4",
			replacement: "line4-updated",
			wantOutput:  "line1\nline2\nline3\n",
			wantFound:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			inputReader := strings.NewReader(test.input)
			var outputBuffer bytes.Buffer
			found, err := ReplaceLine(inputReader, &outputBuffer, test.target, test.replacement)
			if err != nil {
				t.Fatalf("unexpected error during Replace(): %v", err)
			}
			if found != test.wantFound {
				t.Errorf("Replace() found = %v, want = %v", found, test.wantFound)
			}
			if outputBuffer.String() != test.wantOutput {
				t.Errorf("Replace() output = %q, want = %q", outputBuffer.String(), test.wantOutput)
			}
		})
	}
}
