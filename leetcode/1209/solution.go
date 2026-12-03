package solution

import (
	"slices"

	lls "github.com/emirpasic/gods/stacks/linkedliststack"
)

type elem struct {
	lastLetterRepeats int
	char              rune
}

func removeDuplicates(s string, k int) string {
	stack := lls.New()
	// lastLetterRepeats := 0
	for _, x := range s {
		val, ok := stack.Peek()
		if !ok {
			// empty stack
			stack.Push(elem{
				lastLetterRepeats: 1,
				char:              x,
			})

			continue
		}

		topStackElem := val.(elem)

		if topStackElem.char != x {
			stack.Push(elem{
				lastLetterRepeats: 1,
				char:              x,
			})
			continue
		}

		if topStackElem.char == x {

			if topStackElem.lastLetterRepeats+1 >= k {
				for i := 0; i < k-1; i++ {
					stack.Pop()
				}

				continue
			}

			stack.Push(elem{
				lastLetterRepeats: topStackElem.lastLetterRepeats + 1,
				char:              x,
			})
		}
	}

	result := make([]rune, 0)
	for !stack.Empty() {
		val, _ := stack.Pop()
		char := val.(elem).char
		result = append(result, char)
	}

	slices.Reverse(result)

	return string(result)
}
