package functions

import "fmt"

func CleanText(str string) []string {
	var word string
	var words []string
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' && str[i] != '\n' {
			word += string(str[i])
		} else {
			if word != "" {

				words = append(words, word)
				word = ""
			}
		}
	}
	if word != "" {
		words = append(words, word)
	}
	fmt.Println(words)
	fmt.Println(len(words))
	return words
}
