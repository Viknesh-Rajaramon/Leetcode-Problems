package main

func calculateScore(word string, chars string, limits []int) int {
	result, freq := 0, make(map[byte]int)
	for i := range word {
		freq[word[i]]++
	}

	for i := range chars {
		result += min(freq[chars[i]], limits[i])
	}

	return result
}
