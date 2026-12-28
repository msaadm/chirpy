package main

import (
	"testing"
)

func TestFilterBadWords(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			input:    "I had a kerfuffle at work today",
			expected: "I had a **** at work today",
		},
		{
			input:    "What a kerfuffle! I love sharbert, really",
			expected: "What a kerfuffle! I love sharbert, really",
		},
		{
			input:    "myfornax is not the same as fornax",
			expected: "myfornax is not the same as ****",
		},
		{
			input:    "SHARBERT and Fornax went to the market",
			expected: "**** and **** went to the market",
		},
		{
			input:    "Nothing bad here,  just two spaces",
			expected: "Nothing bad here,  just two spaces",
		},
	}

	for _, c := range cases {
		actual := filterBadWords(c.input)
		if actual != c.expected {
			t.Errorf("filterBadWords(%q) = %q, want %q", c.input, actual, c.expected)
		}
	}
}
