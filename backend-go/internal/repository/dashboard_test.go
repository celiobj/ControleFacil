package repository

import "testing"

func TestNormalizeDecimalTextMatchesPrismaDecimalSerialization(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "10500.00", want: "10500"},
		{input: "10500.10", want: "10500.1"},
		{input: "0.00", want: "0"},
		{input: "-1.20", want: "-1.2"},
		{input: "100", want: "100"},
	}
	for _, test := range tests {
		if got := normalizeDecimalText(test.input); got != test.want {
			t.Errorf("normalizeDecimalText(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
