package functions

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

func ApplyFlag(s []string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == "(up)" {
			if i != 0 {
				s[i] = ""
				s[i-1] = strings.ToUpper(s[i-1])
				Clear(s)
				i -= 1
			} else {
				s[i] = ""
				Clear(s)
				i = -1
			}
		} else if s[i] == "(low)" {
			if i != 0 {
				s[i] = ""
				s[i-1] = strings.ToLower(s[i-1])
				Clear(s)
				i -= 1
			} else {
				s[i] = ""
				Clear(s)
				i = -1
			}
		} else if s[i] == "(cap)" {
			if i != 0 {
				s[i] = ""
				s[i-1] = Capitalize(s[i-1])
				Clear(s)
				i -= 1
			} else {
				s[i] = ""
				Clear(s)
				i = -1
			}
		}else if s[i]== "(hex)"{
			if i != 0 {
				s[i] = ""
				value,err:= strconv.ParseInt(s[i-1],16, 64)
				if err != nil{
					log.Fatal("Error:",err)
				}else{
					s[i-1]=strconv.Itoa(int(value))
				}
				Clear(s)
				i -= 1
			} else {
				s[i] = ""
				Clear(s)
				i = -1
			}
			
		}else if s[i]== "(bin)"{
			if i != 0 {
				s[i] = ""
				value,err:= strconv.ParseInt(s[i-1],2, 64)
				if err != nil{
					log.Fatal("Error:",err)
				}else{
					s[i-1]=strconv.Itoa(int(value))
				}
				Clear(s)
				i -= 1
			} else {
				s[i] = ""
				Clear(s)
				i = -1
			}
		}
	}
	fmt.Println(s)
	return s
}
