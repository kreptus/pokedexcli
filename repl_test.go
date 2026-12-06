package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input 		string
		expected 	[]string
	}{
		{
			input:		"  hello world  ",
			expected: 	[]string{"hello", "world"},
		}, 
		{
			input: 		" i am  god",
			expected:	[]string{"i", "am", "god"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("len(%v) != %d", c.expected, len(actual)) 
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected %s, got %s", expectedWord, word)
			}
		}
	}
}
