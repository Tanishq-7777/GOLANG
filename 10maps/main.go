package main

import "fmt"

func main() {
	fmt.Println("Maps in Go lang");

	languages := make(map[string]int)

	languages["Tanishq"] = 1;
	languages["Saxena"] = 2;
	languages["Ted"] = 3;
	languages["Mosby"] = 4;

	fmt.Println(languages)
	fmt.Println(languages["Ted"])
	delete(languages,"Mosby");
	fmt.Println(languages)

	//loops are interesting in go lang

	for key , value := range languages{
		fmt.Println("KEY : ",key,", Value : ",value)
	}


}