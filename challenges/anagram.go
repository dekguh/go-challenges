package challenges

import (
	"fmt"
	"sort"
	"strings"
)

func AnagramChecker() {
	var word1, word2 string
	fmt.Println("Enter the first word: ")
	fmt.Scanln(&word1)
	fmt.Println("Enter the second word: ")
	fmt.Scanln(&word2)

	splitWord1 := strings.Split(strings.ToLower(word1), "")
	splitWord2 := strings.Split(strings.ToLower(word2), "")
	sort.Strings(splitWord1)
	sort.Strings(splitWord2)

	fmt.Println(splitWord1)
	fmt.Println(splitWord2)

	if strings.Join(splitWord1, "") == strings.Join(splitWord2, "") {
		fmt.Println("The words are anagrams")
	} else {
		fmt.Println("The words are not anagrams")
	}
}
