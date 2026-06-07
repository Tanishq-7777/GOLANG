package main

import (
	"fmt"
)

func main() {
	fmt.Println("Here we'll learn about structs they are alternative of classes")

	//In Golang we don't have super and parent

	hitesh := User{"Tanishq","saxena@go.dev",true,19};

	fmt.Println(hitesh)
	fmt.Println(hitesh.Name)
	fmt.Println(hitesh.Age)


	 
}

type User struct{
	Name string
	Email string
	Status bool
	Age int
}