package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	assert.Equal(t, 2, findPeakElement([]int{1, 2, 3, 1}))
}

func TestExample2(t *testing.T) {
	assert.Equal(t, 5, findPeakElement([]int{1, 2, 1, 3, 5, 6, 4}))
}

func TestExample3(t *testing.T) {
	assert.Equal(t, 1, findPeakElement([]int{1, 3, 2}))
}

func TestExample4(t *testing.T) {
	assert.Equal(t, 2, findPeakElement([]int{1, 2, 3}))
}
