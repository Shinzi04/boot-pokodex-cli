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
			input:    "Hello World",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("actual array size is not the same as expected size")
			t.Fail()
		}

		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("Slicing done wrong!")
				t.Fail()
			}
		}
	}
}
