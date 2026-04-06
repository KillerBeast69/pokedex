package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "",
			expected: []string{}, // Edge case: empty string
		},
		{
			input:    "     ",
			expected: []string{}, // Edge case: only spaces
		},
		{
			input:    "HELLO",
			expected: []string{"hello"}, // Edge case: single uppercase word
		},
		{
			input:    "a\twhitespace\n \ttest",
			expected: []string{"a", "whitespace", "test"}, // Edge case: tabs and newlines
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("length of actual string(%d) do not match with expected(%d)", len(actual), len(c.expected))
		}

		for i := range actual {
			word := actual[i]
			expected_word := c.expected[i]

			if word != expected_word {
				t.Errorf("actual word(%s) does not match with expected word(%s)", word, expected_word)
			}
		}
	}
}
