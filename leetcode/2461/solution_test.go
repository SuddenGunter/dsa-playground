package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// func TestExample1(t *testing.T) {
// 	assert.Equal(t, int64(15), maximumSubarraySum([]int{1, 5, 4, 2, 9, 9, 9}, 3))
// }

// func TestExample2(t *testing.T) {
// 	assert.Equal(t, int64(0), maximumSubarraySum([]int{4, 4, 4}, 3))
// }

func TestExample3(t *testing.T) {
	assert.Equal(t, int64(3), maximumSubarraySum([]int{1, 2, 2}, 2))
}
