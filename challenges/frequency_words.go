package challenges

import (
	"fmt"
	"strings"
)

func FrequencyWords() {
	text := "Go Go Power Rangers"
	splittedText := strings.Fields(text)
	wordCount := map[string]int{}

	for _, word := range splittedText {
		wordCount[word]++
	}

	fmt.Println(wordCount)
}
