package main

import "fmt"

//jwtToken := 300000 //!not outside the method

var jwtToken = 300000 //* this is allowed outside the method

var LogginToken = "ghjhdjhghjh" //* This is a Public Variable

func main() {
	var username string = "Tanishq Saxena"
	fmt.Println(username)
	fmt.Printf("Variable is of type %T \n",username)




	var isLoggedIn bool = false
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type %T \n", isLoggedIn)

	var smallVal uint8 = 255 
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type %T \n", smallVal)


	var anotherVar int
	fmt.Println(anotherVar)
	fmt.Printf("Variable is of type %T \n", anotherVar)


	var website  = "saxenatanishq4.xyz"
	fmt.Println(website)	
	fmt.Printf("Variable is of type %T \n", website)


	//* No Var Style Variable
	numberOfUser := 1000
	fmt.Println(numberOfUser)
	fmt.Printf("Variable is of type %T \n", numberOfUser)



	fmt.Println(LogginToken," Is a Public Variable ")
}