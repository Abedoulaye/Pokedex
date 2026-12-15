package main

import "testing"

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " charizard pikachu bulbasaur ",
			expected: []string{"charizard", "pikachu", "bulbasaur"},
		},
		{
			input:    "charizard   ",
			expected: []string{"charizard"},
		},
		{
			input:    "charizard pikachu bulbasaur",
			expected: []string{"charizard", "pikachu", "bulbasaur"},
		},
		{
			input:    "charizard   pikachu  gengar",
			expected: []string{"charizard", "pikachu", "gengar"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Fatalf("got %v, want %v", actual, c.expected)
		}

		for i, v := range actual {
			expectedWord := c.expected[i]
			if v != expectedWord {
				t.Errorf("Error occured in tests, atleast one of the words do not match expected output")
			}
		}
	}
}
