package solution

func characterReplacement(s string, k int) int {
	maxLen, maxLetterOccur := 0, 0
	lettersInOurWindow := make(map[byte]int)
	for l, r := 0, 0; r < len(s); r++ {
		lettersInOurWindow[s[r]]++
		if lettersInOurWindow[s[r]] > maxLetterOccur {
			maxLetterOccur = lettersInOurWindow[s[r]]
		}
		windowLen := r - l + 1
		if windowLen-maxLetterOccur <= k {
			maxLen = windowLen
		} else {
			lettersInOurWindow[s[l]]--
			l++
		}
	}

	return maxLen
}
