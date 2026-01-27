package main

import (
	"os"
	"fmt"
)

func main(){

	
	args := os.Args[1:]
	//if the no arguments provided or more than one
	if len(args) != 1{
		return
	}
	input := os.Args[1]
	
	
	//fmt.Println(Inputlines)

	output:=AsciiArt(input,"standard")
	fmt.Println(output)
}