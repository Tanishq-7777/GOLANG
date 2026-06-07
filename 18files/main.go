package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Here i will learn about file handling.")
	content := "this needs to goin abc.txt"

	file,err := os.Create("./abc.txt")

	if(err!= nil){
		panic(err)
	}

	length,err := io.WriteString(file,content)

	if(err!= nil){
		panic(err)
	}

	fmt.Println("length is : ",length)
	defer file.Close()

	os.WriteFile("abcde.text",[]byte("hey"),0644)

	readFile("abc.txt")
}

func readFile(filename string){
	data,err := os.ReadFile(filename)
	if(err!= nil){
		panic(err)
	}
	fmt.Println(string(data))
}