package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	response, err := http.Get("https://youtube.com/")
	if err != nil {
		panic(err)
	}
	
	fmt.Printf("The Response id not string it is %T\n",response) // it is a type of *http.Resopnse 

	defer response.Body.Close()

	dataBytes,err := io.ReadAll(response.Body)

	if(err != nil){
		panic(err)
	}
	fmt.Println(string(dataBytes))
}