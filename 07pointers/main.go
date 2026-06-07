package main

import "fmt"

func main() {
	fmt.Println("Hey now we will learn about pointers.")

	var ptr *int;

	fmt.Println("The Valye of prt is",ptr)

	myNumber := 23;
	var myNumberPointer = &myNumber;
	fmt.Println("Value of actual Poniter is ",myNumberPointer);
	fmt.Println("Value of actual Poniter is ",*myNumberPointer);

	*myNumberPointer++;
	fmt.Println("Value of actual Poniter is ",*myNumberPointer);


}