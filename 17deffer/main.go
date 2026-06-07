package main

import "fmt"

func main() {
	fmt.Println("Deffer wil execute the deffer statement at the end")

	defer fmt.Println("Tanishq")
	fmt.Println("Saxena")

	//defer uses LIFO

	for i:=0; i<5;i++{
		defer fmt.Println(i)
	}
}