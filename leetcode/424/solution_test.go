package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// func TestExample1(t *testing.T) {
// 	assert.Equal(t, 4, characterReplacement("ABAB", 2))
// }

// func TestExample2(t *testing.T) {
// 	assert.Equal(t, 4, characterReplacement("AABABBA", 1))
// }

func TestExample3(t *testing.T) {
	assert.Equal(t, 3, characterReplacement("ABA", 1))
}

func TestExample4(t *testing.T) {
	assert.Equal(t, 3, characterReplacement("AAA", 1))
}

func TestExample5(t *testing.T) {
	assert.Equal(t, 1, characterReplacement("BAB", 0))
}

func TestExample6(t *testing.T) {
	assert.Equal(t, 3, characterReplacement("AAA", 10))
}
