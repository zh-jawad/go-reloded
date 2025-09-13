package functions

import "unicode"

func Capitalize(s string)string {
	var Result string
	if s == ""{
		return ""
	}
	run := []rune(s)
	run[0] = unicode.ToUpper(run[0])
	Result = string(run)
	return Result
}