package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Here i wil use POST call")

	PerformPostJsonReq()

}


func PerformPostJsonReq(){

	const myUrl = "http://localhost:9999/postApi"

	//fake json payload

	requestBody := strings.NewReader(`
		{
			"user":"Tanishq",
			"password":"tani@123"
		}
	`)

	response,err := http.Post(myUrl,"application/json",requestBody)

	if err!=nil{
		panic(err)
	}
	defer response.Body.Close()

	byteData,err := io.ReadAll(response.Body)
	if err!=nil{
		panic(err)
	}
	fmt.Println(string(byteData))
}