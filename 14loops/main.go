package main

import "fmt"

func main() {
	fmt.Println("Here we will learn about loops")

	//Type 1 loop 

	days := []string{"Monday","Tuesday","Wednesday","Thrusday","Friday","Saturday","Sunday"}

	for i := 0; i<len(days) ; i++{
		fmt.Println(days[i])
	}

	//Type 2 loop

	for i := range days{
		fmt.Println(days[i])
	}

	//Type 3 Loop

	for i,day := range days{
		fmt.Println(day ," -> ",i)
	}


	//Continue Satetments

	for i := 0; i<len(days); i++{
		if(i == 2 ||  i==3){
			continue;
		}
		fmt.Println(days[i])
	}

	i:= 0;
	for i < len(days){
		fmt.Println(days[i]+"hey hey");
		i++
	}
}