package main

import "fmt"

func main() {
	fmt.Println("If else in golang")
	loginCount := 11 

	var result string;

	if(loginCount>10){
		result = "You have good users"
	}else if(loginCount > 5){
		result = "you have intermediate amount of user"
	}else{
		result = "You have very less Users."
	}

	fmt.Println(result) 


	//Web Req Handling

	if num := 3; num<10{
		fmt.Println("Num is less than 10")
	}else{
		fmt.Println("Num is greter than 10")
	}
}