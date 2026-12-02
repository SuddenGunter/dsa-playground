package solution

func canConstruct(ransomNote string, magazine string) bool {
	magazineLetters := make(map[rune]int)

	for _, x := range magazine {
		magazineLetters[x]++
	}

	for _, x := range ransomNote {
		count, ok := magazineLetters[x]
		if !ok || count == 0 {
			return false
		}

		magazineLetters[x]--
	}

	return true
}
