package main

import "fmt"

func main() {
	fmt.Println("Welcome to functions in go lang")
	greeter()

	// func greeterTwo(){
	// 	fmt.Println("Namaste again from go lang")
	// }
	// greeterTwo() -> this is not allowed in go lang func inside another func.


	func (){
		fmt.Println("Another method")
	}() //  -->  This is a IIFE -> immediately invoked function expression.

	result := adder(3,5);

	proResult := proAdder(1,2,3,4,5)
	fmt.Println(result)
	fmt.Println(proResult)


}

func  adder(a int,b int) int {
	return a + b
}

func proAdder(values ...int)int{
	total := 0;

	for _,val := range(values){
		total += val;
	}
	return total
}

func greeter () {
	fmt.Println("Namaste from golang")
}