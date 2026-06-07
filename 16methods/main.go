package main

import "fmt"

func main() {

	tanishq := User{"Tanishq", "saxena@gmail.com", true, 19}

	fmt.Println(tanishq)

	tanishq.GetStatus()

	tanishq.SetStatus("saxena")

	fmt.Println(tanishq)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("Is user Active : ",u.Status);
}
func (u *User) SetStatus(name string){
	u.Name = name
}