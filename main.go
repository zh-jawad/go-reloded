package main

import (
	"fmt"
	"go-reloded/functions"
	"os"
)

func main(){
	if len(os.Args)!= 3{
		fmt.Println("[USAGE]: go run main.go < Input File > < Result File >")
		return
	}
	FileName:= os.Args[1]
	bytes,err:=os.ReadFile(FileName)
	if err != nil{
		fmt.Println("Reading Error:",err)
		return
	}
	Text:= string(bytes)
	cleaned:=functions.CleanText(Text)
	cleaned = functions.ApplyFlag(cleaned)
	fmt.Println(cleaned)
	fmt.Println(len(cleaned))
}