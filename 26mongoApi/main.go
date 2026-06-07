package main

import (
	"fmt"
	"log"
	"net/http"

	router "github.com/Tanishq-7777/mongoApi/Router"
	"github.com/Tanishq-7777/mongoApi/controller"
)

func main() {
	fmt.Println("Here i will connect go with mongoDB and we will use it")
	client := controller.Connect()
	collection := client.Database("Netflix").Collection("Watchlist")
	controller.SetCollection(collection)

	
	r := router.Router()
	log.Fatal(http.ListenAndServe(":9999",r))

}

