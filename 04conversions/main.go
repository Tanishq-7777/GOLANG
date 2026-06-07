package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to our pizza app.")
	fmt.Println("Please rate our pizza between 1 to 5")

	reader := bufio.NewReader(os.Stdin)
	input , _ := reader.ReadString('\n')
	fmt.Println("Thanks for your rating ",input)
	fmt.Printf("Your input type is %T \n",input)

	// numRating,err := strconv.ParseFloat(input,64) //! this will give you error because input has \n in the end like you type rating 4 and enter but \ n auto come now remove this \n.

	numRating,err := strconv.ParseFloat(strings.TrimSpace(input),64)

	

	if err!=nil {
		fmt.Println(err)
	}else{
		fmt.Println("Add 1 to your Rating ",numRating + 1)
	}
}