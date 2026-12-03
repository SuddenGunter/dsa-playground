package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	input := []string{"eat", "tea", "tan", "ate", "nat", "bat"}

	result := groupAnagrams(input)

	assert.ElementsMatch(t, [][]string{
		{"bat"}, {"tan", "nat"}, {"eat", "tea", "ate"},
	}, result)
}

func TestExample2(t *testing.T) {
	input := []string{""}

	result := groupAnagrams(input)

	assert.ElementsMatch(t, [][]string{
		{""},
	}, result)
}

func TestExample3(t *testing.T) {
	input := []string{"a"}

	result := groupAnagrams(input)

	assert.ElementsMatch(t, [][]string{
		{"a"},
	}, result)
}
