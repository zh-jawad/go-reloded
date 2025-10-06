package functions

func Clear(slice []string)[]string{
	var Result []string
	for i:=0 ; i < len(slice) ; i++{
		if slice[i]!= ""{
			Result = append(Result, slice[i])
		}
	}
	return Result
}