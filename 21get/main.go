package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Here we will erform get request.")

	response,err := http.Get("http://localhost:9999/getApi");

	if err != nil{
		panic(err)
	}

	fmt.Println(response.Header)

	byteCount,_ :=  io.ReadAll(response.Body)

	fmt.Println(string(byteCount))
	fmt.Println(len(byteCount))
	
	defer response.Body.Close()

	//Other way to handle APIs -> strings.Builder package

	var responseString strings.Builder

	responseString.Write(byteCount)

	fmt.Println(responseString.String())
	fmt.Println(responseString.Len())



}