package solution

func groupAnagrams(strs []string) [][]string {
	letterFreq := make(map[[26]int][]string)
	for _, x := range strs {
		letterFreq[countLetters(x)] = append(letterFreq[countLetters(x)], x)
	}

	result := make([][]string, 0, len(letterFreq))
	for _, x := range letterFreq {
		result = append(result, x)
	}

	return result
}

func countLetters(s string) [26]int {
	result := [26]int{}
	for _, x := range s {
		result[x-rune('a')]++
	}

	return result
}
