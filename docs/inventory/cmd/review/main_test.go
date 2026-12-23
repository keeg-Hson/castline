package main

import (
	"strings"
	"testing"
)

func TestReviewPrompt(t *testing.T) {
	for _, tc := range []struct{ input, count string }{
		{"APPROVE\n", "1"},
		{"\n", "0"},
		{"", "0"},
		{"yes\n", "0"},
	} {
		var out strings.Builder
		if err := run(strings.NewReader(tc.input), &out); err != nil {
			t.Fatal(err)
		}
		got := out.String()
		if !strings.Contains(got, "ID: demo-01\nLabel: \"Studio tablet\"\nType APPROVE") ||
			!strings.HasSuffix(got, "Records saved: "+tc.count+"\n") {
			t.Errorf("input %q produced %q", tc.input, got)
		}
	}
}
