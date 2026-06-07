package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "Hey welcome to Tanishq Go Lang."
	fmt.Println(welcome)

	// Now we will take user input.

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter your rating for these Holidays out of 10")

	//whatever this reader read we will use that and here comma ok syntax will come. OR error ok syntax.
	input , _ := reader.ReadString('\n')

	fmt.Println("Your Goal is to achieve " + input + "out of 10")

}