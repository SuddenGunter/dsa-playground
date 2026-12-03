package solution

import (
	"slices"

	lls "github.com/emirpasic/gods/stacks/linkedliststack"
)

func removeDuplicates(s string) string {
	stack := lls.New()
	for _, x := range s {
		val, ok := stack.Peek()
		if !ok {
			// empty stack
			stack.Push(x)
			continue
		}

		if val.(rune) == x {
			// duplicate, remove pre-existing
			_, _ = stack.Pop()
			continue
		}

		stack.Push(x)
	}

	result := make([]rune, 0)
	for !stack.Empty() {
		val, _ := stack.Pop()

		result = append(result, val.(rune))
	}

	slices.Reverse(result)

	return string(result)
}
