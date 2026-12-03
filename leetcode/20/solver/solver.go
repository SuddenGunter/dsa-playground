package solver

import lls "github.com/emirpasic/gods/stacks/linkedliststack"

func IsValid(s string) bool {
	stack := lls.New()
	for _, x := range s {
		switch x {
		case '{', '[', '(':
			stack.Push(x)
		case ']', '}', ')':
			prevChar, ok := stack.Pop()
			if !ok {
				return false
			}

			if opposite(x) != prevChar.(rune) {
				return false
			}
		}
	}

	return stack.Empty()
}

func opposite(x rune) rune {
	switch x {
	case ']':
		return '['
	case '}':
		return '{'
	case ')':
		return '('
	default:
		return x
	}
}
