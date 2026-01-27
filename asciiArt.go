package main

import(
	"strings"
	"os"
)

func AsciiArt(input string,bannerFile string) string{
	//read banner file

	data , err := os.ReadFile(bannerFile)
	if err != nil{
		return ""
	}
result :=""
	//split banner file by newline
	lines := strings.Split(string(data), "\n")

	//split input file by newline
	Inputlines := strings.Split(input, "\\n")
for _, textline := range Inputlines{
		if textline == ""{
			result +="\n"
			continue
		}
		for row := 0; row < 8; row++{
			for _, char := range textline{
				asciiIndex := int(char)-32
				bannerLine := asciiIndex*9 + row
				result+=lines[bannerLine]
			}
			result += "\n"
		}
	}
	return result
}