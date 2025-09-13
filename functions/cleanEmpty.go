package functions

func CleanEmpty(slice []string)[]string{
	var Result []string
	for i:=0 ; i< len(slice) ; i++{
		if slice[i]!=""{
			Result = append(Result, slice[i])
		}else{
			continue
		}
	}
	return Result
}