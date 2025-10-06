package main

import (
	"fmt"
	"go-reloded/functions"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("[USAGE]: go run main.go <InputFile> <OutputFile>")
		return
	}
	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	txt := string(bytes)
	Split := strings.Split(txt, "\n")
	newData:=""
	for i, r := range Split {
		newData += functions.Process(string(r))
		if i == len(Split){
			newData+= "\n"
		}
	}
}
