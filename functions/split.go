package functions

func Split(str string)[]string{
	var word string 
	var words []string 
 for i:=0 ; i < len(str) ; i++{
	if str[i]!= ' ' {
		word += string(str[i])
	}else{
		if word != ""{
			words = append(words, word)
			word = ""
		}
	}
 }
 if word != ""{
	words = append(words, word)
 }
 return words
}