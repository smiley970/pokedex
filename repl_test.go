package main


import (
	"testing"
)

func TestCleanInput (t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "Hello world",
			expected: []string{"hello", "world"},
		},
		{
			input: "    HI    ",
			expected: []string{"hi"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("not the same length")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord	{
				t.Errorf("not the same word")
			}
		}
	}
}
