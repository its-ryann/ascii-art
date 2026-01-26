package main

import (
	"os"
	"strings"
	"fmt"
)

func main(){

	
	//args := os.Args[1:]
	// if len(args) != 2{
	// 	return
	// }
	input := os.Args[1]
	
	//read file
	data , err := os.ReadFile("standard")
	if err != nil{
		fmt.Println("Error reading file", err)
		return
	}
	
	lines := strings.Split(string(data), "\n")
	Inputlines := strings.Split(input, "\\n")
	
	//fmt.Println(Inputlines)

	for _, textline := range Inputlines{
		if textline == ""{
			fmt.Println()
			continue
		}
		for row := 0; row < 8; row++{
			for _, char := range textline{
				asciiIndex := int(char)-32
				bannerLine := asciiIndex*9 + row
				fmt.Print(lines[bannerLine])
			}
			fmt.Println()
		}
	}



}