package solution

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	input := "abbaca"

	assert.Equal(t, "ca", removeDuplicates(input))
}

func TestExample2(t *testing.T) {
	input := "azxxzy"

	assert.Equal(t, "ay", removeDuplicates(input))
}
