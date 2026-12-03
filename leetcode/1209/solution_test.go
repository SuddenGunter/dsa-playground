package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	result := removeDuplicates("abcd", 2)

	assert.Equal(t, "abcd", result)
}

func TestExample2(t *testing.T) {
	result := removeDuplicates("aabb", 3)

	assert.Equal(t, "aabb", result)
}

func TestExample3(t *testing.T) {
	result := removeDuplicates("deeedbbcccbdaa", 3)

	assert.Equal(t, "aa", result)
}
