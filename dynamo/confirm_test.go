package dynamo

import (
	"bytes"
	"strings"
	"testing"
)

func TestConfirmDeletion(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		autoConfirm bool
		expected    bool
	}{
		{name: "yes", input: "yes\n", expected: true},
		{name: "y", input: "y\n", expected: true},
		{name: "uppercase YES", input: "YES\n", expected: true},
		{name: "surrounding spaces", input: "  yes  \n", expected: true},
		{name: "no", input: "no\n", expected: false},
		{name: "empty answer defaults to no", input: "\n", expected: false},
		{name: "arbitrary input", input: "delete\n", expected: false},
		{name: "EOF aborts", input: "", expected: false},
		{name: "auto-confirm skips prompt", input: "", autoConfirm: true, expected: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			actual := confirmDeletion(strings.NewReader(test.input), &out, "my-table", test.autoConfirm)
			if actual != test.expected {
				t.Errorf("confirmDeletion(%q, autoConfirm=%v) = %v, expected %v", test.input, test.autoConfirm, actual, test.expected)
			}
			if test.autoConfirm && out.Len() != 0 {
				t.Errorf("expected no prompt with auto-confirm, got %q", out.String())
			}
			if !test.autoConfirm && !strings.Contains(out.String(), "my-table") {
				t.Errorf("expected prompt to name the table, got %q", out.String())
			}
		})
	}
}
