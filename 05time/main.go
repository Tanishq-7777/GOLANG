package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to study time in GOLANG")

	presentTime := time.Now()

	fmt.Println(presentTime)
	fmt.Println(presentTime.Format("01-02-2006  15:04:05  Monday"))

	createdDate := time.Date(2018,time.December,07,11,30,20,1000,time.UTC)
	fmt.Println(createdDate)
	fmt.Println(createdDate.Format("01-02-2006 15:04:05 Monday"))
}