package main

import (
	"bytes"
	"strings"
	"testing"
)

// The dispatcher only finds conventions and hands off to them. Called without a
// convention it knows, it says what it knows and exits with status 2 (a usage error).
func TestRunReportsKnownConventions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string // each must appear in what it prints
	}{
		{
			name: "no arguments",
			args: nil,
			want: []string{"usage: convention <convention> <command>", "commits"},
		},
		{
			name: "unknown convention",
			args: []string{"nope", "check"},
			want: []string{`unknown convention "nope"`, "commits"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if code != 2 {
				t.Errorf("exit status = %d, want 2", code)
			}
			for _, w := range tt.want {
				if !strings.Contains(stderr.String(), w) {
					t.Errorf("output %q doesn't contain %q", stderr.String(), w)
				}
			}
		})
	}
}
