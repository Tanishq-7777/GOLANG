package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Here we will learn about switch case in go lang.")

	rand.Seed(time.Now().UnixNano())

	diceNumber := rand.Intn(6)+1

	fmt.Println("The value of Dice Number is ",diceNumber)

	switch(diceNumber){
	case 1:
		fmt.Println("The Number is 1");
	case 2:
		fmt.Println("Move 2 points")
	
	case 3:
		fmt.Println("Move 3 points")
	
	case 4:
		fmt.Println("Move 4 points")
	
	case 5:
		fmt.Println("Move 5 points")
	
	case 6:
		fmt.Println("Move 6 points")
	
	default:
	fmt.Println("What was that?")
	}
}