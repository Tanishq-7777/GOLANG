package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Wel come to learn Slices")
	var fruits = []string{"Apple","Mango"}
	fmt.Println(fruits)
	fmt.Printf("%T is the type of your fruitList\n",fruits)
	fruits = append(fruits, "Banana","Pinieapple")
	fmt.Println(fruits)
	fruits = append(fruits[1:3])
	fmt.Println(fruits)


	//Make a slice using make()

	highScore := make([]int, 4)

	highScore[0] = 250;
	highScore[1] = 355
	highScore[2] = 260;
	highScore[3] = 265;
	// highScore[4] = 454; -> this will cause Error

	highScore = append(highScore, 454,545,252);

	fmt.Println(highScore)
	sort.Ints(highScore)
	fmt.Println(highScore)
	fmt.Println(sort.IntsAreSorted(highScore))


	// How to remove a value from slices based on index
	var courses = []string{"Namaste DSA","Namaste Nodejs","Namaste ReactJs","Namaste System Design"}
	fmt.Println(courses)
	var index int = 2;
	courses = append(courses[:index],courses[index+1:]...)
	fmt.Println(courses)
	var newCourses = courses[:1]
	fmt.Println(newCourses)




}