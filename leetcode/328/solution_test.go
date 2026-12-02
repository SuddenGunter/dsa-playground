package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	assert.False(t, canConstruct("a", "b"))
}

func TestExample2(t *testing.T) {
	assert.False(t, canConstruct("aa", "ab"))
}

func TestExample3(t *testing.T) {
	assert.True(t, canConstruct("aa", "aab"))
}
