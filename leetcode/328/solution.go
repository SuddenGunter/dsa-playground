package solution

func canConstruct(ransomNote string, magazine string) bool {
	ransomNoteLetters := make(map[rune]int)
	magazineLetters := make(map[rune]int)

	for _, x := range ransomNote {
		ransomNoteLetters[x]++
	}

	for _, x := range magazine {
		magazineLetters[x]++
	}

	for l, count := range ransomNoteLetters {
		res, ok := magazineLetters[l]
		if !ok || res < count {
			return false
		}
	}

	return true
}
