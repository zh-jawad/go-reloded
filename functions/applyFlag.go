package functions

import (
	"log"
	"strconv"
	"strings"
)

func ApplyFlag(clean []string) []string {
	for i := 0; i < len(clean); i++ {
		if clean[i] == "(cap)" && i != 0 {
			clean[i-1] = Capitalize(clean[i-1])
			clean[i] = ""
		} else if clean[i] == "(cap)" && i == 0 {
			clean[i] = ""
		} else if clean[i] == "(up)" && i != 0 {
			clean[i-1] = strings.ToUpper(clean[i-1])
			clean[i] = ""
		} else if clean[i] == "(up)" && i == 0 {
			clean[i] = ""
		} else if clean[i] == "(low)" && i != 0 {
			clean[i-1] = strings.ToLower(clean[i-1])
			clean[i] = ""
		} else if clean[i] == "(low)" && i == 0 {
			clean[i] = ""
		} else if clean[i] == "(hex)" && i != 0 {
			nmb, err := strconv.Atoi(clean[i])
			if err != nil {
				log.Fatal("Atoi Error:", err)
			}
			clean[i-1] = strconv.FormatInt(int64(nmb), 16)
			clean[i] = ""
		} else if clean[i] == "(hex)" && i == 0 {
			clean[i] = ""
		} else if clean[i] == "(bin)" && i != 0 {
			nmb, err := strconv.Atoi(clean[i])
			if err != nil {
				log.Fatal("Atoi Error:", err)
			}
			clean[i-1] = strconv.FormatInt(int64(nmb), 2)
			clean[i] = ""
		} else if clean[i] == "(bin)" && i == 0 {
			clean[i] = ""
		}
	}
	clean = CleanEmpty(clean)
	return clean
}
