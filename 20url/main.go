package main

import (
	"fmt"
	"net/url"
)

const myUrl string = "https://meetzyy.tanishqsaxena:8080/meetings?meetingid=abc@123&meetingNumber=abc@456"


func main() {
	fmt.Println("Here i wil handle url.")

	result,_ := url.Parse(myUrl)
	fmt.Println(result)
	fmt.Println(result.Scheme);
	fmt.Println(result.Host);
	fmt.Println(result.Port());
	fmt.Println(result.RawQuery)//this will give you params as strings

	qParams := result.Query() // it is a map of query params.

	for key,val := range qParams{
		fmt.Println(key," -> ",val)
	}


	// How to construct url :
	partsOfUrl := &url.URL{
		Scheme: "https",
		Host: "meetzyy.tanishqsaxnea.xyz",
		Path: "/",
	}

	anotherUrl := partsOfUrl.String();
	fmt.Println(anotherUrl)

}